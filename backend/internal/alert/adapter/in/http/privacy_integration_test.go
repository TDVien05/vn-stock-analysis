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
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"stock-analysis/backend/db"
	alerthttp "stock-analysis/backend/internal/alert/adapter/in/http"
	alertpg "stock-analysis/backend/internal/alert/adapter/out/postgres"
	alert "stock-analysis/backend/internal/alert/application"
	"stock-analysis/backend/internal/alert/domain"
	platformpg "stock-analysis/backend/internal/platform/postgres"
)

type dir struct{}

func (dir) Exists(context.Context, string) (bool, error) { return true, nil }

type pub struct{}

func (pub) Publish(context.Context, []domain.SymbolCount) error { return nil }

type market struct{ last atomic.Value }

func (m *market) Quote(context.Context, string) (domain.Quote, bool) {
	return domain.Quote{Last: m.last.Load().(float64), Time: time.Now()}, true
}
func (*market) DailyVolumes(context.Context, string) ([]domain.DayVolume, error) { return nil, nil }

type news struct{ list []domain.Article }

func (n *news) Important(context.Context, string) ([]domain.Article, error) { return n.list, nil }

type contacts struct{}

func (contacts) Email(context.Context, string) (string, error) { return "a@example.com", nil }

type mailer struct{ sent atomic.Int32 }

func (*mailer) Configured() bool { return true }
func (m *mailer) Send(context.Context, string, string, string) error {
	time.Sleep(20 * time.Millisecond) // widen the window for a double claim
	m.sent.Add(1)
	return nil
}

// Against a real Postgres: users never see each other's alerts or notifications, a concurrent fire
// notifies exactly once, a re-armed alert can fire again, one article notifies once, and emails are
// claimed once.
func TestAlertsEndToEnd(t *testing.T) {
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
			ON CONFLICT (lower(email)) DO UPDATE SET role = 'user' RETURNING id::text`, "alert-"+name+"@test.local").Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `DELETE FROM alerts WHERE user_id = $1`, id); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, `DELETE FROM notifications WHERE user_id = $1`, id); err != nil {
			t.Fatal(err)
		}
		users[name] = id
	}

	mk, nw, ml := &market{}, &news{}, &mailer{}
	mk.last.Store(100.0)
	repo := alertpg.NewRepository(pool)
	svc := alert.NewService(alert.Deps{
		Repo: repo, Symbols: dir{}, Pub: pub{}, Market: mk, News: nw, Contacts: contacts{}, Mailer: ml,
		Cfg: alert.Settings{Max: 10, NewsMaxSymbols: 5, AppURL: "http://localhost:3000"},
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	gin.SetMode(gin.TestMode)
	r := gin.New()
	alerthttp.Routes(r.Group("/api/v1"), alerthttp.Deps{
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), UC: svc,
		Auth:   func(*gin.Context) {},
		UserID: func(c *gin.Context) string { return users[c.GetHeader("X-User")] },
		Max:    10,
	})
	call := func(user, method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("X-User", user)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
	type notes struct {
		Notifications []struct{ ID, URL string } `json:"notifications"`
		Unread        int                        `json:"unread"`
	}
	notesOf := func(user string) notes {
		var n notes
		if err := json.Unmarshal(call(user, "GET", "/api/v1/notifications", "").Body.Bytes(), &n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// A creates an alert; the same alert twice is a conflict.
	body := `{"symbol":"FPT","kind":"price_above","threshold":110,"email":true,"locale":"en"}`
	w := call("a", "POST", "/api/v1/alerts", body)
	var created struct{ ID string }
	if w.Code != 201 || json.Unmarshal(w.Body.Bytes(), &created) != nil || created.ID == "" {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if w := call("a", "POST", "/api/v1/alerts", body); w.Code != 409 {
		t.Fatalf("duplicate: %d %s", w.Code, w.Body)
	}
	if w := call("b", "POST", "/api/v1/alerts", body); w.Code != 201 { // same alert, other user: fine
		t.Fatalf("b create: %d %s", w.Code, w.Body)
	}
	path := "/api/v1/alerts/" + created.ID

	// B cannot touch A's alert, and a malformed id is 404 too.
	for _, c := range []struct{ user, method, path, body string }{
		{"b", "PATCH", path, `{"active":false}`},
		{"b", "DELETE", path, ""},
		{"a", "PATCH", "/api/v1/alerts/not-a-uuid", `{"active":false}`},
		{"a", "DELETE", "/api/v1/alerts/not-a-uuid", ""},
	} {
		if w := call(c.user, c.method, c.path, c.body); w.Code != 404 {
			t.Errorf("%s %s: %d %s", c.method, c.path, w.Code, w.Body)
		}
	}
	if w := call("b", "GET", "/api/v1/alerts", ""); strings.Contains(w.Body.String(), created.ID) {
		t.Fatalf("b lists a's alert: %s", w.Body)
	}

	// Concurrent fire of the same evaluated alert notifies once.
	var a domain.Alert
	all, err := repo.List(ctx, users["a"])
	if err != nil || len(all) != 1 {
		t.Fatalf("%v %v", all, err)
	}
	a = all[0]
	var fired atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := repo.Fire(ctx, domain.Fire{Alert: a, Ref: time.Now().Format(time.RFC3339Nano), Value: 111})
			if err != nil {
				t.Error(err)
			}
			if ok {
				fired.Add(1)
			}
		}()
	}
	wg.Wait()
	if fired.Load() != 1 || len(notesOf("a").Notifications) != 1 {
		t.Fatalf("fired %d times, %d notifications", fired.Load(), len(notesOf("a").Notifications))
	}
	if ok, _ := repo.Fire(ctx, domain.Fire{Alert: a, Ref: "later", Value: 112}); ok {
		t.Fatal("an inactive price alert fired again")
	}

	// B sees none of it, and B's mark-as-read leaves A's unread.
	if n := notesOf("b"); len(n.Notifications) != 0 || n.Unread != 0 {
		t.Fatalf("b sees %+v", n)
	}
	call("b", "POST", "/api/v1/notifications/read", `{"upTo":"`+time.Now().Add(time.Hour).Format(time.RFC3339Nano)+`"}`)
	if n := notesOf("a"); n.Unread != 1 {
		t.Fatalf("a unread %d", n.Unread)
	}

	// Re-arm allows a second notification (only while the condition does not hold).
	if w := call("a", "PATCH", path, `{"active":true}`); w.Code != 200 {
		t.Fatalf("re-arm: %d %s", w.Code, w.Body)
	}
	all, _ = repo.List(ctx, users["a"])
	a = all[0]
	if !a.Active || !a.ArmedAt.After(created0(t, pool, created.ID)) {
		t.Fatalf("not re-armed: %+v", a)
	}
	if ok, err := repo.Fire(ctx, domain.Fire{Alert: a, Ref: "second", Value: 111}); err != nil || !ok {
		t.Fatalf("second fire: %v %v", ok, err)
	}
	// Changing the threshold between evaluate and fire stops the fire.
	if w := call("a", "PATCH", path, `{"threshold":150}`); w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if ok, _ := repo.Fire(ctx, domain.Fire{Alert: a, Ref: "stale", Value: 111}); ok {
		t.Fatal("fired with a stale threshold")
	}

	// The same news URL notifies once, however many passes see it.
	if w := call("a", "POST", "/api/v1/alerts", `{"symbol":"FPT","kind":"news","email":false}`); w.Code != 201 {
		t.Fatalf("news alert: %d %s", w.Code, w.Body)
	}
	pub := time.Now().Add(time.Hour)
	nw.list = []domain.Article{{Title: "FPT lãi ròng", URL: "https://example.com/a", PublishedAt: &pub}}
	for i := 0; i < 3; i++ {
		if err := svc.EvaluateNews(ctx); err != nil {
			t.Fatal(err)
		}
	}
	n := notesOf("a")
	urls := 0
	for _, x := range n.Notifications {
		if x.URL == "https://example.com/a" {
			urls++
		}
	}
	if urls != 1 || len(n.Notifications) != 3 {
		t.Fatalf("news notifications %d of %d", urls, len(n.Notifications))
	}

	// Two instances delivering at once send each pending email once (the two price fires).
	var dw sync.WaitGroup
	for i := 0; i < 2; i++ {
		dw.Add(1)
		go func() {
			defer dw.Done()
			if err := svc.DeliverEmails(ctx); err != nil {
				t.Error(err)
			}
		}()
	}
	dw.Wait()
	svc.DeliverEmails(ctx)
	if ml.sent.Load() != 2 {
		t.Fatalf("sent %d emails, want 2", ml.sent.Load())
	}

	// Marking read up to now clears A's unread count; deleting the alert keeps its notifications.
	call("a", "POST", "/api/v1/notifications/read", `{"upTo":"`+time.Now().Add(time.Hour).Format(time.RFC3339Nano)+`"}`)
	if n := notesOf("a"); n.Unread != 0 {
		t.Fatalf("unread %d", n.Unread)
	}
	if w := call("a", "DELETE", path, ""); w.Code != http.StatusNoContent {
		t.Fatalf("%d", w.Code)
	}
	if n := notesOf("a"); len(n.Notifications) != 3 {
		t.Fatalf("notifications after delete: %d", len(n.Notifications))
	}
}

// created0 is the creation time of the alert, to prove a re-arm moved armed_at.
func created0(t *testing.T, pool *pgxpool.Pool, id string) time.Time {
	t.Helper()
	var at time.Time
	if err := pool.QueryRow(context.Background(), `SELECT created_at FROM alerts WHERE id = $1`, id).Scan(&at); err != nil {
		t.Fatal(err)
	}
	return at
}
