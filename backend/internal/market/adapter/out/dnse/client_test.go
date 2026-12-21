package dnse

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetOHLCSendsSignedRequest(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/price/ohlc" {
			t.Errorf("path %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("type") != "STOCK" || q.Get("symbol") != "HPG" || q.Get("resolution") != "1D" || q.Get("from") == "" || q.Get("to") == "" {
			t.Errorf("query %v", q)
		}
		if r.Header.Get("X-Api-Key") != "k" || r.Header.Get("version") != "v" || r.Header.Get("Date") == "" ||
			!strings.HasPrefix(r.Header.Get("X-Signature"), `Signature keyId="k"`) {
			t.Errorf("headers %v", r.Header)
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	now := time.Now()
	body, err := c.GetOHLC(context.Background(), OHLCQuery{Type: "STOCK", Symbol: "HPG", Resolution: "1D", From: now.Add(-time.Hour), To: now})
	if err != nil || string(body) != `{"ok":true}` {
		t.Fatalf("body=%s err=%v", body, err)
	}
}

func TestRetriesOn429ThenSucceeds(t *testing.T) {
	var n atomic.Int32
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) < 3 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`[]`))
	})
	if _, err := c.Get(context.Background(), "/x", nil); err != nil || n.Load() != 3 {
		t.Fatalf("calls=%d err=%v", n.Load(), err)
	}
}

func TestNoRetryOnClientErrorAndErrorCode(t *testing.T) {
	var n atomic.Int32
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"status":"error","code":"OA-400"}`))
	})
	_, err := c.Get(context.Background(), "/x", nil)
	ae, ok := err.(*APIError)
	if !ok || ae.Status != 400 || ae.Code != "OA-400" || n.Load() != 1 {
		t.Fatalf("err=%v calls=%d", err, n.Load())
	}
}

func TestUntilResetParsesRetryAfterForms(t *testing.T) {
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	for name, tc := range map[string]struct {
		h    http.Header
		want time.Duration
	}{
		"seconds":          {http.Header{"Retry-After": {"7"}}, 7 * time.Second},
		"http date":        {http.Header{"Retry-After": {now.Add(30 * time.Second).Format(http.TimeFormat)}}, 30 * time.Second},
		"date in the past": {http.Header{"Retry-After": {now.Add(-time.Minute).Format(http.TimeFormat)}}, 0},
		"date past falls back to reset header": {http.Header{
			"Retry-After":       {now.Add(-time.Minute).Format(http.TimeFormat)},
			"X-Ratelimit-Reset": {"4"}}, 4 * time.Second},
		"garbage": {http.Header{"Retry-After": {"soon"}}, 0},
	} {
		if got := untilReset(tc.h, now); got != tc.want {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
}

func TestOHLCValidatesInput(t *testing.T) {
	c := testClient(t, func(http.ResponseWriter, *http.Request) {})
	if _, err := c.GetOHLC(context.Background(), OHLCQuery{}); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestNewClientRequiresCredentials(t *testing.T) {
	if _, err := NewClient(Config{Env: "sandbox", RatePerSecond: 1}, slog.Default()); err == nil {
		t.Fatal("expected missing credentials error")
	}
}

// Several worker loops share the client: after a 429 none of them may call before the wait is over.
func TestRateLimitAnswerHoldsEveryCaller(t *testing.T) {
	var n atomic.Int32
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		if n.Add(1) == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`[]`))
	})
	c.cfg.MaxRetries = 0
	c.backoff = func(int) time.Duration { return 150 * time.Millisecond }
	if _, err := c.Get(context.Background(), "/x", nil); err == nil {
		t.Fatal("expected the rate-limit error")
	}
	start := time.Now()
	if _, err := c.Get(context.Background(), "/y", nil); err != nil || time.Since(start) < 100*time.Millisecond {
		t.Fatalf("second caller waited %v, err=%v", time.Since(start), err)
	}
}
