package http

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"stock-analysis/backend/db"
	journalpg "stock-analysis/backend/internal/journal/adapter/out/postgres"
	"stock-analysis/backend/internal/journal/application"
	platformpg "stock-analysis/backend/internal/platform/postgres"
)

// Runs against a real PostgreSQL: set TEST_DATABASE_URL (the database gets the migrations).
func TestExportImportIsPrivateEndToEnd(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	migrations, err := fs.Sub(db.Migrations, "migrations")
	require.NoError(t, err)
	require.NoError(t, platformpg.Migrate(migrations, url))
	pool, err := pgxpool.New(ctx, url)
	require.NoError(t, err)
	defer pool.Close()
	newUser := func(email string) (id string) {
		require.NoError(t, pool.QueryRow(ctx, `INSERT INTO users (email, password_hash) VALUES ($1, 'x') RETURNING id`, email).Scan(&id))
		return id
	}
	stamp := time.Now().Format("150405.000000")
	alice, bob := newUser("csv-alice"+stamp+"@t.test"), newUser("csv-bob"+stamp+"@t.test")

	svc := application.NewService(application.Deps{
		Repo: journalpg.NewRepository(pool), Files: memFiles{}, Symbols: allSymbols{}, Prices: fixedPrice{},
		Cfg: application.Settings{MaxTrades: 100, MaxImageBytes: 1 << 20, MaxImagesEach: 2},
	})
	gin.SetMode(gin.TestMode)
	r := gin.New()
	Routes(r.Group("/api/v1"), Deps{
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), UC: svc, MaxImageBytes: 1 << 20,
		Auth:   func(c *gin.Context) {},
		UserID: func(c *gin.Context) string { return c.GetHeader("X-Test-User") },
	})
	call := func(who, method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/api/v1/journal"+path, strings.NewReader(body))
		req.Header.Set("X-Test-User", who)
		req.Header.Set("Content-Type", "text/csv")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	count := func(who string) int {
		var j struct{ Trades []json.RawMessage }
		require.NoError(t, json.Unmarshal(call(who, "GET", "", "").Body.Bytes(), &j))
		return len(j.Trades)
	}

	file := "date,symbol,side,price,quantity,fee,reason\n" +
		"2026-03-02,hpg,buy,25.000,100,1.000,\"he said \"\"go\"\"\nsecond line\"\n" +
		"2026-03-05,HPG,sell,26000,40,,=1+1\n"
	w := call(alice, "POST", "/import?dryRun=true", file)
	require.Equal(t, 200, w.Code, w.Body.String())
	assert.JSONEq(t, `{"dryRun":true,"rows":2,"added":2,"duplicates":0}`, w.Body.String())
	assert.Equal(t, 0, count(alice))
	w = call(alice, "POST", "/import", file)
	require.Equal(t, 200, w.Code, w.Body.String())
	assert.JSONEq(t, `{"dryRun":false,"rows":2,"added":2,"duplicates":0}`, w.Body.String())
	assert.Equal(t, 2, count(alice))

	// Export, vi flavour: attachment, BOM, ';' and "private, no-store".
	w = call(alice, "GET", "/export?locale=vi", "")
	require.Equal(t, 200, w.Code)
	assert.Equal(t, `attachment; filename="nhat-ky-giao-dich.csv"`, w.Header().Get("Content-Disposition"))
	assert.Equal(t, "text/csv; charset=utf-8", w.Header().Get("Content-Type"))
	assert.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
	exported := w.Body.String()
	require.True(t, strings.HasPrefix(exported, "\xEF\xBB\xBFdate;symbol;side;price;quantity;fee;tax;take_profit;stop_loss;emotion;tags;reason;review\n"))
	assert.Contains(t, exported, "'=1+1")
	assert.Contains(t, call(alice, "GET", "/export?locale=en", "").Body.String(), "date,symbol,side")
	assert.Equal(t, 400, call(alice, "GET", "/export", "").Code)

	// Round trip: importing the export again adds nothing, in both flavours.
	w = call(alice, "POST", "/import", exported)
	require.Equal(t, 200, w.Code, w.Body.String())
	assert.JSONEq(t, `{"dryRun":false,"rows":2,"added":0,"duplicates":2}`, w.Body.String())
	assert.Equal(t, 2, count(alice))

	// Bob sees nothing of Alice's, and importing goes only into his own journal.
	assert.Equal(t, "\xEF\xBB\xBFdate;symbol;side;price;quantity;fee;tax;take_profit;stop_loss;emotion;tags;reason;review\n",
		call(bob, "GET", "/export?locale=vi", "").Body.String())
	w = call(bob, "POST", "/import", exported)
	require.Equal(t, 200, w.Code, w.Body.String())
	assert.JSONEq(t, `{"dryRun":false,"rows":2,"added":2,"duplicates":0}`, w.Body.String())
	assert.Equal(t, 2, count(bob))
	assert.Equal(t, 2, count(alice))

	// Errors: nothing is written, and the answer carries the row codes.
	oversell := "date,symbol,side,price,quantity\n2026-04-01,HPG,sell,26000,500\n2026-04-02,VNM,buy,60000,1\n"
	w = call(bob, "POST", "/import", oversell)
	require.Equal(t, 422, w.Code)
	var e struct {
		Error struct{ Code string }
		Rows  []struct {
			Line int
			Code string
		}
		ErrorCount int
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &e))
	assert.Equal(t, "import_invalid", e.Error.Code)
	assert.Equal(t, 1, e.ErrorCount)
	require.Len(t, e.Rows, 1)
	assert.Equal(t, 2, e.Rows[0].Line)
	assert.Equal(t, "oversell", e.Rows[0].Code)
	assert.Equal(t, 2, count(bob))

	assert.Equal(t, 400, call(bob, "POST", "/import", "a,b\n1,2\n").Code)
	assert.Equal(t, 400, call(bob, "POST", "/import?dryRun=maybe", file).Code)
	big := bytes.Repeat([]byte("x"), 1<<20+1)
	w = call(bob, "POST", "/import", string(big))
	assert.Equal(t, 413, w.Code)
	assert.Contains(t, w.Body.String(), "import_unreadable")
}
