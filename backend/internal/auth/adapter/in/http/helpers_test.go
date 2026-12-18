package http

import (
	"context"
	"github.com/gin-gonic/gin"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	auth "stock-analysis/backend/internal/auth/application"
	user "stock-analysis/backend/internal/auth/domain"
	"stock-analysis/backend/internal/auth/port/in"
	"stock-analysis/backend/internal/platform/httpx"
	"strings"
	"time"
)

type fakeAuth struct{}

var testUser = user.User{ID: "u1", Email: "a@b.vn", FullName: "A", Role: user.RoleUser}

func (fakeAuth) Login(_ context.Context, email, password string) (in.AuthTokens, error) {
	if email != "a@b.vn" || password != "pw" {
		return in.AuthTokens{}, user.ErrInvalidCredentials
	}
	return tokens(), nil
}

func (fakeAuth) Refresh(_ context.Context, rt string) (in.AuthTokens, error) {
	if rt != "rt-1" {
		return in.AuthTokens{}, auth.ErrInvalidRefreshToken
	}
	return tokens(), nil
}

func (fakeAuth) Logout(context.Context, string) error { return nil }

func (fakeAuth) Me(context.Context, string) (user.User, error) { return testUser, nil }

func (fakeAuth) VerifyAccessToken(t string) (in.AccessIdentity, error) {
	if t != "at-1" {
		return in.AccessIdentity{}, auth.ErrInvalidAccessToken
	}
	return in.AccessIdentity{UserID: "u1", Role: user.RoleUser}, nil
}

func tokens() in.AuthTokens {
	return in.AuthTokens{AccessToken: "at-1", AccessExpiresAt: time.Now().Add(time.Minute),
		RefreshToken: "rt-1", RefreshExpiresAt: time.Now().Add(time.Hour), User: testUser}
}

type allowAll struct{}

func (allowAll) Allow(context.Context, string, int, time.Duration) (bool, error) { return true, nil }

func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	r := httpx.NewEngine(httpx.EngineOptions{Log: log})
	Routes(r.Group("/api/v1"), Deps{
		Log: log, Auth: fakeAuth{}, RateLimiter: allowAll{},
		Cookie: CookieOptions{Secure: true}, LoginRateMax: 10, LoginRateSpan: time.Minute,
	})
	return r
}

func do(r http.Handler, method, path, body string, mod func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if mod != nil {
		mod(req)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}
