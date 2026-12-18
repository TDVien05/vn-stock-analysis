package http

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"stock-analysis/backend/internal/news/domain"
)

type fakeNews struct {
	digest  domain.Digest
	summary domain.Summary
	err     error
	locale  string
}

func (f *fakeNews) Articles(context.Context, string) (domain.Digest, error) { return f.digest, f.err }
func (f *fakeNews) Summarize(_ context.Context, _ string, locale string) (domain.Summary, error) {
	f.locale = locale
	return f.summary, f.err
}

type countLimiter struct{ n, limit int }

func (c *countLimiter) Allow(context.Context, string, int, time.Duration) (bool, error) {
	c.n++
	return c.n <= c.limit, nil
}

func newRouter(n *fakeNews, signedIn bool, rl *countLimiter) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	auth := func(c *gin.Context) {
		if !signedIn {
			c.AbortWithStatus(http.StatusUnauthorized)
			return
		}
		c.Next()
	}
	deps := Deps{
		Log: slog.New(slog.NewTextHandler(io.Discard, nil)), News: n, Auth: auth,
		UserID: func(*gin.Context) string { return "user-1" }, ListRateMax: 100, SummaryRateMax: 100, RateWin: time.Minute,
	}
	if rl != nil {
		deps.RateLimiter = rl
	}
	Routes(r.Group("/api/v1"), deps)
	return r
}

func do(r http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestListNeedsSignIn(t *testing.T) {
	if w := do(newRouter(&fakeNews{}, false, nil), http.MethodGet, "/api/v1/news/FPT", ""); w.Code != http.StatusUnauthorized {
		t.Fatalf("status %d", w.Code)
	}
}

func TestListReturnsArticles(t *testing.T) {
	at := time.Date(2026, 12, 8, 10, 52, 0, 0, time.UTC)
	n := &fakeNews{digest: domain.Digest{Symbol: "FPT", FetchedAt: at, Articles: []domain.Article{
		{URL: "https://cafef.vn/a", Title: "Niềm vui của FPT", Snippet: "s", Source: "CafeF", PublishedAt: &at},
	}}}
	w := do(newRouter(n, true, nil), http.MethodGet, "/api/v1/news/FPT", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status %d %s", w.Code, w.Body)
	}
	var body struct {
		Symbol   string           `json:"symbol"`
		Articles []map[string]any `json:"articles"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Symbol != "FPT" || len(body.Articles) != 1 || body.Articles[0]["url"] != "https://cafef.vn/a" {
		t.Fatalf("body: %s", w.Body)
	}
	if _, ok := body.Articles[0]["content"]; ok {
		t.Fatal("page content must never be returned")
	}
}

func TestSummaryPassesLocale(t *testing.T) {
	n := &fakeNews{summary: domain.Summary{Symbol: "FPT", Locale: "en", Text: "Key news", Model: "m"}}
	w := do(newRouter(n, true, nil), http.MethodPost, "/api/v1/news/FPT/summary", `{"locale":"en"}`)
	if w.Code != http.StatusOK || n.locale != "en" || !strings.Contains(w.Body.String(), `"text":"Key news"`) {
		t.Fatalf("status %d locale %q body %s", w.Code, n.locale, w.Body)
	}
}

func TestErrorCodes(t *testing.T) {
	for err, want := range map[error]struct {
		status int
		code   string
	}{
		domain.ErrInvalidSymbol:    {422, "validation_error"},
		domain.ErrUnknownSymbol:    {404, CodeUnknownSymbol},
		domain.ErrNoNews:           {404, CodeNoNews},
		domain.ErrNotConfigured:    {503, CodeNotConfigured},
		domain.ErrQuota:            {503, CodeQuota},
		domain.ErrBusy:             {503, CodeBusy},
		domain.ErrLLMNotConfigured: {503, CodeLLMNotConfigured},
		domain.ErrAdvice:           {502, CodeLLMFailed},
		domain.ErrSourceFailed:     {502, CodeSourceFailed},
	} {
		w := do(newRouter(&fakeNews{err: err}, true, nil), http.MethodPost, "/api/v1/news/FPT/summary", `{"locale":"vi"}`)
		if w.Code != want.status || !strings.Contains(w.Body.String(), `"code":"`+want.code+`"`) {
			t.Errorf("%v: status %d body %s, want %d %s", err, w.Code, w.Body, want.status, want.code)
		}
	}
}

func TestSummaryRateLimitedPerUser(t *testing.T) {
	r := newRouter(&fakeNews{summary: domain.Summary{Symbol: "FPT"}}, true, &countLimiter{limit: 1})
	if w := do(r, http.MethodPost, "/api/v1/news/FPT/summary", `{}`); w.Code != http.StatusOK {
		t.Fatalf("first: %d", w.Code)
	}
	if w := do(r, http.MethodPost, "/api/v1/news/FPT/summary", `{}`); w.Code != http.StatusTooManyRequests {
		t.Fatalf("second: %d", w.Code)
	}
}
