package dnse

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testClient(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	cfg := Config{Env: "sandbox", BaseURL: srv.URL, APIKey: "k", APISecret: "s", APIVersion: "v", DateHeader: "Date",
		RatePerSecond: 1000, MaxRetries: 2, Timeout: 5 * time.Second}
	c, err := NewClient(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	c.http = srv.Client()
	c.backoff = func(int) time.Duration { return time.Millisecond }
	return c
}
