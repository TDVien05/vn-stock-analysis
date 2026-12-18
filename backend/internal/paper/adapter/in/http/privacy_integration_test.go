package http_test

import (
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"stock-analysis/backend/db"
	paperhttp "stock-analysis/backend/internal/paper/adapter/in/http"
	paperpg "stock-analysis/backend/internal/paper/adapter/out/postgres"
	paper "stock-analysis/backend/internal/paper/application"
	"stock-analysis/backend/internal/paper/domain"
	"stock-analysis/backend/internal/paper/port/out"
	platformpg "stock-analysis/backend/internal/platform/postgres"
)

type fakeMarket struct {
	now      time.Time
	matching bool
	priceAt  time.Time
}

func (m *fakeMarket) Session(context.Context) (out.Session, error) {
	return out.Session{Matching: m.matching}, nil
}
func (m *fakeMarket) WorkingDates(context.Context) ([]string, error) {
	return []string{"2026-12-14", "2026-12-15", "2026-12-16", "2026-12-17"}, nil
}
func (m *fakeMarket) Last(context.Context, string) (int64, time.Time, bool, error) {
	return 50_000, m.priceAt, true, nil
}

// Against a real Postgres: fills follow the session and price rules, concurrent buys cannot overdraw,
// and one user never sees or resets another's account.
func TestPaperTradingEndToEnd(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	migrations, err := fs.Sub(db.Migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	if err := platformpg.Migrate(migrations, url); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	users := map[string]string{}
	for _, name := range []string{"a", "b"} {
		var id string
		err := pool.QueryRow(ctx, `INSERT INTO users (email, password_hash, role) VALUES ($1, 'x', 'user')
			ON CONFLICT (lower(email)) DO UPDATE SET role = 'user' RETURNING id::text`, "paper-"+name+"@test.local").Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `DELETE FROM paper_accounts WHERE user_id = $1`, id); err != nil {
			t.Fatal(err)
		}
		users[name] = id
	}

	monday := time.Date(2026, 12, 14, 10, 0, 0, 0, domain.Zone)
	market := &fakeMarket{now: monday, matching: true, priceAt: monday}
	svc := paper.NewService(paperpg.NewRepository(pool), market,
		paper.Settings{InitialCash: 100_000_000, MaxOrders: 100, MaxPriceAge: 15 * time.Minute},
		func() time.Time { return market.now })
	gin.SetMode(gin.TestMode)
	r := gin.New()
	paperhttp.Routes(r.Group("/api/v1"), paperhttp.Deps{
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), UC: svc,
		Auth:   func(*gin.Context) {},
		UserID: func(c *gin.Context) string { return users[c.GetHeader("X-User")] },
	})
	call := func(user, method, path, body string) (int, map[string]any) {
		req := httptest.NewRequest(method, "/api/v1/paper"+path, strings.NewReader(body))
		req.Header.Set("X-User", user)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		var m map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &m)
		return w.Code, m
	}
	order := func(user, side string, qty int) (int, string) {
		b, _ := json.Marshal(map[string]any{"symbol": "fpt", "side": side, "quantity": qty, "price": 1})
		code, m := call(user, http.MethodPost, "/orders", string(b))
		if e, ok := m["error"].(map[string]any); ok {
			return code, e["code"].(string)
		}
		return code, ""
	}
	expect := func(what string, code int, got string, wantCode int, want string) {
		t.Helper()
		if code != wantCode || got != want {
			t.Errorf("%s: %d %q, want %d %q", what, code, got, wantCode, want)
		}
	}

	market.matching = false
	c, e := order("a", "buy", 100)
	expect("closed market", c, e, 409, "market_closed")
	market.matching, market.priceAt = true, monday.Add(-16*time.Minute)
	c, e = order("a", "buy", 100)
	expect("stale price", c, e, 503, "price_unavailable")
	market.priceAt = monday.AddDate(0, 0, -1)
	c, e = order("a", "buy", 100)
	expect("yesterday's price", c, e, 503, "price_unavailable")
	market.priceAt = monday

	// Ten orders of 1,000 shares at 50,000 at once: only one fits in 100 million with its fee.
	var wg sync.WaitGroup
	var mu sync.Mutex
	codes := map[int]int{}
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, _ := order("a", "buy", 1000)
			mu.Lock()
			codes[c]++
			mu.Unlock()
		}()
	}
	wg.Wait()
	if codes[201] != 1 || codes[409] != 9 {
		t.Fatalf("concurrent buys: %v", codes)
	}
	// The price in the request body is ignored.
	_, acc := call("a", http.MethodGet, "", "")
	if acc["cash"].(float64) != 100_000_000-50_000_000-75_000 {
		t.Fatalf("cash %v", acc["cash"])
	}

	c, e = order("a", "sell", 1000)
	expect("before T+2", c, e, 409, "not_settled")
	market.now = time.Date(2026, 12, 16, 13, 0, 0, 0, domain.Zone)
	market.priceAt = market.now

	c, e = order("b", "sell", 100)
	expect("B sells A's shares", c, e, 409, "insufficient_shares")
	_, other := call("b", http.MethodGet, "", "")
	if other["cash"].(float64) != 100_000_000 || len(other["fills"].([]any)) != 0 {
		t.Fatalf("B sees something: %v", other)
	}
	if c, _ := call("b", http.MethodPost, "/reset", ""); c != 204 {
		t.Fatal(c)
	}

	c, e = order("a", "sell", 1000)
	expect("after T+2", c, e, 201, "")
	_, acc = call("a", http.MethodGet, "", "")
	// Sold at the buy price: the loss is the two fees and the tax.
	if acc["realized"].(float64) != -(75_000+75_000+50_000) || len(acc["fills"].([]any)) != 2 {
		t.Fatalf("after sell: %v", acc)
	}
	if c, _ := call("a", http.MethodPost, "/reset", ""); c != 204 {
		t.Fatal(c)
	}
	_, acc = call("a", http.MethodGet, "", "")
	if acc["cash"].(float64) != 100_000_000 || len(acc["fills"].([]any)) != 0 {
		t.Fatalf("after reset: %v", acc)
	}
}
