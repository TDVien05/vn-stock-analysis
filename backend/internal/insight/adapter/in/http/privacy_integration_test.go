package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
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

	"stock-analysis/backend/db"
	insightpg "stock-analysis/backend/internal/insight/adapter/out/postgres"
	"stock-analysis/backend/internal/insight/application"
	"stock-analysis/backend/internal/insight/domain"
	"stock-analysis/backend/internal/platform/httpx"
	platformpg "stock-analysis/backend/internal/platform/postgres"
)

type memFiles map[string][]byte

func (m memFiles) Put(_ context.Context, k string, b []byte, _ string) error { m[k] = b; return nil }
func (m memFiles) Get(_ context.Context, k string) ([]byte, error)           { return m[k], nil }
func (m memFiles) Delete(_ context.Context, k string) error                  { delete(m, k); return nil }

// Runs against a real PostgreSQL: set TEST_DATABASE_URL (the database gets the migrations).
func TestSavedReadingsArePrivateEndToEnd(t *testing.T) {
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

	// The migration goes down and up again.
	for _, f := range []string{"000012_ai_insights.down.sql", "000012_ai_insights.up.sql"} {
		sql, err := fs.ReadFile(migrations, f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
	}

	user := func(email string) (id string) {
		err := pool.QueryRow(ctx, `INSERT INTO users (email, password_hash) VALUES ($1, 'x') RETURNING id`, email).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	stamp := time.Now().Format("150405.000000")
	alice, bob := user("alice"+stamp+"@t.test"), user("bob"+stamp+"@t.test")

	repo := insightpg.NewRepository(pool)
	files := memFiles{}
	svc := application.NewService(application.Deps{
		Store: repo, Files: files, MaxSaved: 50, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	gin.SetMode(gin.TestMode)
	r := httpx.NewEngine(httpx.EngineOptions{Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	Routes(r.Group("/api/v1"), Deps{
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Analyst: svc, RateLimiter: allowAll{}, RateMax: 100, RateWin: time.Minute,
		Auth:   func(c *gin.Context) {},
		UserID: func(c *gin.Context) string { return c.GetHeader("X-Test-User") },
	})
	call := func(who, method, path, ctype string, body []byte) (int, []byte) {
		req := httptest.NewRequest(method, "/api/v1/insight"+path, bytes.NewReader(body))
		req.Header.Set("X-Test-User", who)
		if ctype != "" {
			req.Header.Set("Content-Type", ctype)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code, w.Body.Bytes()
	}

	save := func(who, symbol string, at time.Time) domain.SavedReading {
		x, err := repo.Insert(ctx, domain.SavedReading{
			UserID: who, Symbol: symbol, Style: domain.StyleSwing, Locale: "vi", Text: "bí mật của " + who, Model: "m",
			PromptVersion: "p", Sections: []string{"a"}, Data: domain.DataStatus{State: domain.DataClosed, SessionDate: "2026-12-17"},
			Technical: &domain.Technical{Bars: 30, LastDate: at, LastClose: 54.5}, GeneratedAt: at,
		})
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	mine := save(alice, "FPT", now)
	if again := save(alice, "FPT", now); again.ID != mine.ID {
		t.Fatal("the same reading must be one row")
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, image.NewGray(image.Rect(0, 0, 8, 8)))
	pic := buf.Bytes()

	// Every route: the owner gets it, anyone else (and a malformed id) gets 404 with nothing leaked.
	if code, res := call(alice, "PUT", "/saved/"+mine.ID+"/chart", "image/png", pic); code != 200 || !strings.Contains(string(res), `"hasChart":true`) {
		t.Fatalf("upload: %d %s", code, res)
	}
	if code, res := call(alice, "GET", "/saved/"+mine.ID, "", nil); code != 200 || !strings.Contains(string(res), "bí mật của "+alice) || !strings.Contains(string(res), `"criteria"`) {
		t.Fatalf("get: %d %s", code, res)
	}
	if code, res := call(alice, "GET", "/saved/"+mine.ID+"/chart", "", nil); code != 200 || !bytes.Equal(res, pic) {
		t.Fatalf("chart: %d", code)
	}
	for _, id := range []string{mine.ID, "not-a-uuid", "00000000-0000-0000-0000-000000000000"} {
		for _, c := range []struct{ method, path, ctype string }{
			{"GET", "/saved/" + id, ""}, {"GET", "/saved/" + id + "/chart", ""},
			{"PUT", "/saved/" + id + "/chart", "image/png"}, {"DELETE", "/saved/" + id, ""},
		} {
			who := bob
			if id != mine.ID {
				who = alice
			}
			if code, res := call(who, c.method, c.path, c.ctype, pic); code != 404 || strings.Contains(string(res), "bí mật") {
				t.Errorf("%s %s as %s: %d %s", c.method, c.path, who, code, res)
			}
		}
	}
	if code, res := call(bob, "GET", "/saved", "", nil); code != 200 || strings.Contains(string(res), mine.ID) {
		t.Fatalf("bob's list: %d %s", code, res)
	}
	if code, res := call(alice, "GET", "/saved?symbol=fpt", "", nil); code != 200 || !strings.Contains(string(res), mine.ID) || strings.Contains(string(res), "bí mật") {
		t.Fatalf("alice's list: %d %s", code, res)
	}
	if code, res := call(alice, "GET", "/saved?symbol=VNM", "", nil); code != 200 || strings.TrimSpace(string(res)) != "[]" {
		t.Fatalf("filter: %d %s", code, res)
	}
	// Only the newest 50 of a user stay, with their pictures; another user's rows stay untouched.
	for i := 0; i < 54; i++ {
		save(alice, "VNM", now.Add(time.Duration(i+1)*time.Minute))
	}
	bobs := save(bob, "FPT", now)
	keys, err := repo.Trim(ctx, alice, 50)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM ai_insights WHERE user_id = $1`, alice).Scan(&n)
	if n != 50 || len(keys) != 1 { // 5 rows go, one of them had a picture
		t.Fatalf("kept %d, removed %d keys", n, len(keys))
	}
	if _, err := repo.Get(ctx, alice, mine.ID); err == nil {
		t.Fatal("the oldest reading must be the one removed")
	}
	if _, err := repo.Get(ctx, bob, bobs.ID); err != nil {
		t.Fatal("another user's reading must stay")
	}
	foundKey := false
	for _, k := range keys {
		foundKey = foundKey || k == fmt.Sprintf("insight/%s/%s.png", alice, mine.ID)
	}
	if !foundKey {
		t.Fatalf("the removed picture's key must come back: %v", keys)
	}

	if code, _ := call(bob, "DELETE", "/saved/"+bobs.ID, "", nil); code != 204 {
		t.Fatalf("delete: %d", code)
	}
	var m map[string]any
	if code, res := call(bob, "GET", "/saved/"+bobs.ID, "", nil); code != 404 || json.Unmarshal(res, &m) != nil {
		t.Fatalf("after delete: %d", code)
	}
}
