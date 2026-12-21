package http

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	auth "stock-analysis/backend/internal/auth/application"
	"stock-analysis/backend/internal/auth/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

type stubGoogle struct {
	err    error
	locale string
	called bool
}

func (s *stubGoogle) GoogleStart(context.Context, string) (in.GoogleStartResult, error) {
	return in.GoogleStartResult{AuthURL: "https://accounts.google.com/o/oauth2/v2/auth?x=1", State: "st-1"}, nil
}

func (s *stubGoogle) GoogleCallback(context.Context, in.GoogleCallbackInput) (in.GoogleCallbackResult, error) {
	s.called = true
	return in.GoogleCallbackResult{Tokens: tokens(), Locale: s.locale}, s.err
}

func googleRouter(g in.GoogleSignIn) *gin.Engine { return googleRouterWith(g, allowAll{}) }

type denyAll struct{}

func (denyAll) Allow(context.Context, string, int, time.Duration) (bool, error) { return false, nil }

func googleRouterWith(g in.GoogleSignIn, rl httpx.RateLimiter) *gin.Engine {
	gin.SetMode(gin.TestMode)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	r := httpx.NewEngine(httpx.EngineOptions{Log: log})
	Routes(r.Group("/api/v1"), Deps{Log: log, Auth: fakeAuth{}, RateLimiter: rl, Cookie: CookieOptions{Secure: true},
		LoginRateMax: 10, LoginRateSpan: time.Minute, RegistrationEnabled: true, Google: g})
	return r
}

func get(r http.Handler, path string, cookie string) *httptest.ResponseRecorder {
	return do(r, http.MethodGet, path, "", func(req *http.Request) {
		if cookie != "" {
			req.AddCookie(&http.Cookie{Name: googleCookieName, Value: cookie})
		}
	})
}

func cookieNamed(w *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// assertLocal checks a redirect never leaves this site: a path, not a URL.
func assertLocal(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	require.Equal(t, http.StatusFound, w.Code)
	loc := w.Header().Get("Location")
	assert.True(t, strings.HasPrefix(loc, "/") && !strings.HasPrefix(loc, "//"), loc)
	return loc
}

func TestGoogleOptionsFlag(t *testing.T) {
	assert.Contains(t, get(googleRouter(&stubGoogle{}), "/api/v1/auth/options", "").Body.String(), `"google":true`)
	assert.Contains(t, get(googleRouter(nil), "/api/v1/auth/options", "").Body.String(), `"google":false`)
}

func TestGoogleStartOffRedirectsToLogin(t *testing.T) {
	w := get(googleRouter(nil), "/api/v1/auth/google/start?locale=en", "")
	assert.Equal(t, "/en/login?error=google_unavailable", assertLocal(t, w))
	assert.Equal(t, "/vi/login?error=google_unavailable", assertLocal(t, get(googleRouter(nil), "/api/v1/auth/google/start?locale=//evil.test", "")))
}

func TestGoogleStartSetsStateCookie(t *testing.T) {
	w := get(googleRouter(&stubGoogle{}), "/api/v1/auth/google/start?locale=vi", "")
	require.Equal(t, http.StatusFound, w.Code)
	assert.True(t, strings.HasPrefix(w.Header().Get("Location"), "https://accounts.google.com/o/oauth2/v2/auth"))
	c := cookieNamed(w, googleCookieName)
	require.NotNil(t, c)
	assert.Equal(t, "st-1", c.Value)
	assert.True(t, c.HttpOnly)
	assert.True(t, c.Secure)
	assert.Equal(t, http.SameSiteLaxMode, c.SameSite)
	assert.Equal(t, "/api/v1/auth/google", c.Path)
	assert.Equal(t, 600, c.MaxAge)
}

func TestGoogleCallbackSuccess(t *testing.T) {
	g := &stubGoogle{locale: "en"}
	w := get(googleRouter(g), "/api/v1/auth/google/callback?state=st-1&code=c", "st-1")
	assert.Equal(t, "/en/dashboard", assertLocal(t, w))
	assert.True(t, g.called)
	rt := cookieNamed(w, RefreshCookieName)
	require.NotNil(t, rt)
	assert.Equal(t, "rt-1", rt.Value)
	assert.True(t, rt.HttpOnly)
	assert.Less(t, cookieNamed(w, googleCookieName).MaxAge, 0, "state cookie is cleared")
}

func TestGoogleCallbackStateMismatch(t *testing.T) {
	for name, tc := range map[string]struct{ query, cookie string }{
		"different":      {"?state=other&code=c", "st-1"},
		"no cookie":      {"?state=st-1&code=c", ""},
		"no state query": {"?code=c", "st-1"},
	} {
		g := &stubGoogle{locale: "en"}
		w := get(googleRouter(g), "/api/v1/auth/google/callback"+tc.query, tc.cookie)
		assert.Equal(t, "/vi/login?error=google_failed", assertLocal(t, w), name)
		assert.False(t, g.called, name)
		assert.Nil(t, cookieNamed(w, RefreshCookieName), name)
		assert.Less(t, cookieNamed(w, googleCookieName).MaxAge, 0, name)
	}
}

func TestGoogleCallbackFailureMapping(t *testing.T) {
	for err, want := range map[error]string{
		auth.ErrGoogleDenied:             "/en/login?error=google_denied",
		auth.ErrGoogleRegistrationClosed: "/en/login?error=registration_closed",
		auth.ErrGoogleEmailUnverified:    "/en/login?error=google_failed",
		auth.ErrGoogleExchange:           "/en/login?error=google_failed",
		context.DeadlineExceeded:         "/en/login?error=google_failed",
	} {
		w := get(googleRouter(&stubGoogle{err: err, locale: "en"}), "/api/v1/auth/google/callback?state=s&code=c", "s")
		assert.Equal(t, want, assertLocal(t, w), err.Error())
		assert.Nil(t, cookieNamed(w, RefreshCookieName))
		assert.Less(t, cookieNamed(w, googleCookieName).MaxAge, 0)
	}
}

func TestGoogleCallbackIgnoresInjectedLocale(t *testing.T) {
	w := get(googleRouter(&stubGoogle{locale: "//evil.test"}), "/api/v1/auth/google/callback?state=s&code=c&locale=//evil.test", "s")
	assert.Equal(t, "/vi/dashboard", assertLocal(t, w))
}

func TestRateLimitedGoogleNavigationRedirectsToLogin(t *testing.T) {
	r := googleRouterWith(&stubGoogle{}, denyAll{})
	assert.Equal(t, "/en/login?error=google_failed", assertLocal(t, get(r, "/api/v1/auth/google/start?locale=en", "")))
	assert.Equal(t, "/vi/login?error=google_failed", assertLocal(t, get(r, "/api/v1/auth/google/start?locale=//evil.test", "")))
	assert.Equal(t, "/vi/login?error=google_failed", assertLocal(t, get(r, "/api/v1/auth/google/callback?state=a&code=b", "a")))
	// Other routes keep the JSON 429.
	assert.Equal(t, http.StatusTooManyRequests, do(r, http.MethodPost, "/api/v1/auth/login", `{}`, nil).Code)
}
