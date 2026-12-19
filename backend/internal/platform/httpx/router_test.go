package httpx

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// clientIP asks the engine who it thinks the caller is, for a request arriving from peer.
func clientIP(t *testing.T, trusted []string, peer, xff string) string {
	t.Helper()
	r := NewEngine(EngineOptions{Log: slog.New(slog.NewTextHandler(io.Discard, nil)), TrustedProxies: trusted})
	r.GET("/ip", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })
	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.RemoteAddr = peer + ":1234"
	req.Header.Set("X-Forwarded-For", xff)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Body.String()
}

func TestClientIPTrustsOnlyListedProxies(t *testing.T) {
	// A faked header from a stranger is ignored, so the rate limit cannot be dodged by rotating it.
	if got := clientIP(t, []string{"10.0.0.0/8"}, "203.0.113.9", "1.2.3.4"); got != "203.0.113.9" {
		t.Errorf("untrusted peer: got %s, want its own address", got)
	}
	// Behind the trusted proxy the real client is the last address the proxy appended, not a faked first one.
	if got := clientIP(t, []string{"10.0.0.0/8"}, "10.0.0.5", "6.6.6.6, 198.51.100.7"); got != "198.51.100.7" {
		t.Errorf("trusted proxy: got %s, want 198.51.100.7", got)
	}
	// No trusted proxies at all: always the socket address.
	if got := clientIP(t, nil, "10.0.0.5", "1.2.3.4"); got != "10.0.0.5" {
		t.Errorf("no proxies: got %s", got)
	}
}

func TestLimitBodyRejectsAnOversizedBody(t *testing.T) {
	r := gin.New()
	r.POST("/x", LimitBody(20), func(c *gin.Context) {
		var b struct{ A string }
		if c.ShouldBindJSON(&b) != nil {
			c.Status(http.StatusBadRequest)
		}
	})
	for body, want := range map[string]int{`{"a":"ok"}`: http.StatusOK, `{"a":"` + strings.Repeat("x", 50) + `"}`: http.StatusBadRequest} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(body)))
		if w.Code != want {
			t.Errorf("%d bytes: got %d, want %d", len(body), w.Code, want)
		}
	}
}
