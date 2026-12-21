package tinyfish

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"stock-analysis/backend/internal/news/domain"
	"stock-analysis/backend/internal/news/port/out"
)

type budget struct {
	allow bool
	used  int
}

func (b *budget) AllowN(_ context.Context, _ string, n, _ int, _ time.Duration) (bool, error) {
	b.used += n
	return b.allow, nil
}

// newTestClient points both endpoints at a TLS test server (HTTPS only, as in production) and records
// the waits instead of sleeping.
func newTestClient(t *testing.T, h http.HandlerFunc) (*Client, *[]time.Duration, *budget) {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	b := &budget{allow: true}
	c, err := New(Config{APIKey: "secret-key", SearchURL: srv.URL, FetchURL: srv.URL, MaxRetries: 2, SearchPerMinute: 20, FetchPerMinute: 100},
		b, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	c.http = srv.Client()
	var waits []time.Duration
	c.sleep = func(_ context.Context, d time.Duration) error { waits = append(waits, d); return nil }
	return c, &waits, b
}

func TestNewRefusesPlainHTTP(t *testing.T) {
	if _, err := New(Config{SearchURL: "http://api.search.tinyfish.ai", FetchURL: "https://api.fetch.tinyfish.ai"}, nil, slog.Default()); err == nil {
		t.Fatal("http URL accepted")
	}
}

func TestSearchSendsParamsAndParses(t *testing.T) {
	c, _, b := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.Method != http.MethodGet || r.Header.Get("X-API-Key") != "secret-key" {
			t.Errorf("method %s key %q", r.Method, r.Header.Get("X-API-Key"))
		}
		if q.Get("query") != "FPT" || q.Get("domain_type") != "news" || q.Get("location") != "VN" ||
			q.Get("language") != "vi" || q.Get("include_domains") != "cafef.vn,vietstock.vn" || q.Get("recency_minutes") != "43200" {
			t.Errorf("query params: %v", q)
		}
		_, _ = io.WriteString(w, `{"query":"FPT","results":[
			{"position":1,"site_name":"cafef.vn","publisher":"CafeF","title":"Niềm vui của FPT","snippet":"s","url":"https://cafef.vn/a.chn","date":"2026-12-08T10:52:00Z"},
			{"position":2,"site_name":"m.cafef.vn","title":"Tag","snippet":"s","url":"https://cafef.vn/fpt.html","date":"2 giờ trước"}],
			"total_results":2,"page":0}`)
	})
	list, err := c.Search(context.Background(), out.SearchQuery{
		Query: "FPT", Domains: []string{"cafef.vn", "vietstock.vn"}, RecencyMinutes: 43200, Location: "VN", Language: "vi",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Source != "CafeF" || list[0].PublishedAt == nil || list[1].Source != "m.cafef.vn" || list[1].DateText != "2 giờ trước" {
		t.Fatalf("parsed: %+v", list)
	}
	if b.used != 1 {
		t.Fatalf("budget used %d, want 1", b.used)
	}
}

func TestFetchKeepsGoodPagesAndCountsURLs(t *testing.T) {
	c, _, b := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if r.Method != http.MethodPost || body["format"] != "markdown" || len(body["urls"].([]any)) != 3 {
			t.Errorf("request: %s %v", r.Method, body)
		}
		_, _ = io.WriteString(w, `{"results":[
			{"url":"https://a.vn/1","text":"# Bài 1"},
			{"url":"https://a.vn/2","text":null}],
			"errors":[{"url":"https://a.vn/3","error":"target_http_error","status":403}]}`)
	})
	pages, err := c.Fetch(context.Background(), []string{"https://a.vn/1", "https://a.vn/2", "https://a.vn/3"})
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 1 || pages[0].URL != "https://a.vn/1" || pages[0].Text != "# Bài 1" {
		t.Fatalf("pages: %+v", pages)
	}
	if b.used != 3 {
		t.Fatalf("budget used %d, want 3 (one per URL)", b.used)
	}
}

func TestDailyAllowanceIsNotRetried(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
	}{
		"402 credits": {402, `{"error":{"code":"INSUFFICIENT_CREDITS","details":{"non_retryable":true}}}`},
		"429 daily":   {429, `{"error":{"code":"RATE_LIMIT_EXCEEDED","details":{"reason":"free_allowance_exhausted"}}}`},
	} {
		t.Run(name, func(t *testing.T) {
			var calls atomic.Int32
			c, waits, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			})
			_, err := c.Search(context.Background(), out.SearchQuery{Query: "FPT"})
			if !errors.Is(err, domain.ErrQuota) {
				t.Fatalf("want ErrQuota, got %v", err)
			}
			if calls.Load() != 1 || len(*waits) != 0 {
				t.Fatalf("calls %d waits %v, want no retry", calls.Load(), *waits)
			}
		})
	}
}

func TestPerMinuteLimitIsRetriedWithRetryAfter(t *testing.T) {
	var calls atomic.Int32
	c, waits, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "3")
			w.WriteHeader(429)
			_, _ = io.WriteString(w, `{"error":{"code":"RATE_LIMIT_EXCEEDED"}}`)
			return
		}
		_, _ = io.WriteString(w, `{"results":[]}`)
	})
	if _, err := c.Search(context.Background(), out.SearchQuery{Query: "FPT"}); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 || len(*waits) != 1 || (*waits)[0] != 3*time.Second {
		t.Fatalf("calls %d waits %v, want one retry after 3s", calls.Load(), *waits)
	}
}

func TestBackoffAcceptsRetryAfterDate(t *testing.T) {
	c, waits, _ := newTestClient(t, func(http.ResponseWriter, *http.Request) {})
	now := time.Now()
	for _, tc := range []struct {
		name, v  string
		min, max time.Duration
	}{
		{"date", now.Add(20 * time.Second).UTC().Format(http.TimeFormat), 18 * time.Second, 21 * time.Second},
		{"date capped", now.Add(10 * time.Minute).UTC().Format(http.TimeFormat), 30 * time.Second, 30 * time.Second},
		{"past date falls back to backoff", now.Add(-time.Minute).UTC().Format(http.TimeFormat), time.Second, 2 * time.Second},
	} {
		*waits = nil
		if err := c.backoff(context.Background(), 0, tc.v); err != nil || len(*waits) != 1 {
			t.Fatalf("%s: err %v waits %v", tc.name, err, *waits)
		}
		if w := (*waits)[0]; w < tc.min || w > tc.max {
			t.Errorf("%s: waited %v, want %v..%v", tc.name, w, tc.min, tc.max)
		}
	}
}

func TestRetryTakesBudgetAndStopsWhenUsedUp(t *testing.T) {
	var calls atomic.Int32
	c, _, b := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(503)
	})
	if _, err := c.Search(context.Background(), out.SearchQuery{Query: "FPT"}); !errors.Is(err, domain.ErrSourceFailed) {
		t.Fatalf("want ErrSourceFailed, got %v", err)
	}
	if b.used != 3 { // first call plus two retries
		t.Fatalf("budget used %d, want 3", b.used)
	}
	// The budget runs out after the first call: the retry must not be sent.
	calls.Store(0)
	var b2 *budget
	c2, _, b3 := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		b2.allow = false
		w.WriteHeader(503)
	})
	b2 = b3
	_, err := c2.Search(context.Background(), out.SearchQuery{Query: "FPT"})
	if !errors.Is(err, domain.ErrBusy) || calls.Load() != 1 {
		t.Fatalf("err %v calls %d, want ErrBusy after one call", err, calls.Load())
	}
}

func TestServerErrorsGiveUpAfterMaxRetries(t *testing.T) {
	var calls atomic.Int32
	c, waits, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(503)
	})
	_, err := c.Search(context.Background(), out.SearchQuery{Query: "FPT"})
	if !errors.Is(err, domain.ErrSourceFailed) {
		t.Fatalf("want ErrSourceFailed, got %v", err)
	}
	if calls.Load() != 3 || len(*waits) != 2 {
		t.Fatalf("calls %d waits %v, want 3 calls and 2 backoffs", calls.Load(), *waits)
	}
	if (*waits)[1] < 2*time.Second || (*waits)[1] > 3*time.Second {
		t.Fatalf("second backoff %v, want 2s plus jitter", (*waits)[1])
	}
}

func TestAuthErrorIsNotRetried(t *testing.T) {
	var calls atomic.Int32
	c, _, _ := newTestClient(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(401)
		_, _ = io.WriteString(w, `{"error":{"code":"INVALID_API_KEY"}}`)
	})
	_, err := c.Search(context.Background(), out.SearchQuery{Query: "FPT"})
	if !errors.Is(err, domain.ErrSourceFailed) || calls.Load() != 1 {
		t.Fatalf("err %v calls %d", err, calls.Load())
	}
}

func TestBudgetUsedUpFailsFast(t *testing.T) {
	c, _, b := newTestClient(t, func(http.ResponseWriter, *http.Request) { t.Error("called TinyFish over budget") })
	b.allow = false
	if _, err := c.Search(context.Background(), out.SearchQuery{Query: "FPT"}); !errors.Is(err, domain.ErrBusy) {
		t.Fatalf("want ErrBusy, got %v", err)
	}
}

func TestNoKeyMeansNotConfigured(t *testing.T) {
	c, _, _ := newTestClient(t, func(http.ResponseWriter, *http.Request) {})
	c.cfg.APIKey = ""
	if _, err := c.Search(context.Background(), out.SearchQuery{Query: "FPT"}); !errors.Is(err, domain.ErrNotConfigured) {
		t.Fatalf("want ErrNotConfigured, got %v", err)
	}
}
