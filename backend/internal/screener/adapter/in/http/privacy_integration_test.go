package http_test

import (
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"log/slog"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"stock-analysis/backend/db"
	platformpg "stock-analysis/backend/internal/platform/postgres"
	screenerhttp "stock-analysis/backend/internal/screener/adapter/in/http"
	screenerpg "stock-analysis/backend/internal/screener/adapter/out/postgres"
	screener "stock-analysis/backend/internal/screener/application"
)

// Against a real Postgres: users never see or delete each other's filters, names are unique per user,
// the per-user limit holds, and a malformed id is 404.
func TestSavedFiltersPrivacy(t *testing.T) {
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
			ON CONFLICT (lower(email)) DO UPDATE SET role = 'user' RETURNING id::text`, "screener-"+name+"@test.local").Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `DELETE FROM screener_filters WHERE user_id = $1`, id); err != nil {
			t.Fatal(err)
		}
		users[name] = id
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	screenerhttp.Routes(r.Group("/api/v1"), screenerhttp.Deps{
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), UC: screener.NewService(screenerpg.NewRepository(pool), 2),
		Auth:   func(*gin.Context) {},
		UserID: func(c *gin.Context) string { return users[c.GetHeader("X-User")] },
		Max:    2,
	})
	call := func(user, method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-User", user)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	const base = "/api/v1/screener/filters"
	body := `{"name":"Blue","criteria":{"index":"vn30","minPrice":20.5,"maxChange":3}}`

	w := call("a", "POST", base, body)
	var created struct {
		ID       string
		Criteria map[string]any
	}
	if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &created) != nil || created.ID == "" ||
		created.Criteria["index"] != "VN30" || created.Criteria["minPrice"] != 20.5 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := call("a", "POST", base, body); w.Code != 409 {
		t.Fatalf("duplicate name: %d %s", w.Code, w.Body)
	}
	if w := call("b", "POST", base, body); w.Code != 201 { // same name, other user: fine
		t.Fatalf("b create: %d %s", w.Code, w.Body)
	}

	// B cannot see or delete A's filter; a malformed id is 404 too.
	if w := call("b", "GET", base, ""); strings.Contains(w.Body.String(), created.ID) {
		t.Fatalf("b lists a's filter: %s", w.Body)
	}
	for _, c := range []struct{ user, id string }{{"b", created.ID}, {"a", "not-a-uuid"}} {
		if w := call(c.user, "DELETE", base+"/"+c.id, ""); w.Code != 404 {
			t.Errorf("delete %s as %s: %d %s", c.id, c.user, w.Code, w.Body)
		}
	}
	if w := call("a", "GET", base, ""); !strings.Contains(w.Body.String(), created.ID) {
		t.Fatalf("a lost the filter: %s", w.Body)
	}

	// The limit is per user (2 here).
	if w := call("a", "POST", base, `{"name":"Two","criteria":{"marketId":"STO"}}`); w.Code != 201 {
		t.Fatalf("second: %d %s", w.Code, w.Body)
	}
	if w := call("a", "POST", base, `{"name":"Three","criteria":{"marketId":"STO"}}`); w.Code != 422 {
		t.Fatalf("third: %d %s", w.Code, w.Body)
	}
	if w := call("a", "DELETE", base+"/"+created.ID, ""); w.Code != 204 {
		t.Fatalf("delete: %d", w.Code)
	}
	if w := call("a", "DELETE", base+"/"+created.ID, ""); w.Code != 404 {
		t.Fatalf("delete twice: %d", w.Code)
	}
}
