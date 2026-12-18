package http

import (
	"context"
	"fmt"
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

// fakeAuth answers by input so tests can reach every error branch.
type fakeAuth struct{ resetOff bool }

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

func (fakeAuth) Register(_ context.Context, email, password, name string) (in.AuthTokens, error) {
	switch {
	case email == "taken@b.vn":
		return in.AuthTokens{}, user.ErrEmailTaken
	case len(password) < 8:
		return in.AuthTokens{}, fmt.Errorf("%w: password too short", user.ErrValidation)
	}
	return tokens(), nil
}

func (fakeAuth) UpdateProfile(_ context.Context, _, name string) (user.User, error) {
	if name == "bad" {
		return user.User{}, user.ErrValidation
	}
	u := testUser
	u.FullName = name
	return u, nil
}

func (fakeAuth) ChangePassword(_ context.Context, _, current, next string) (in.AuthTokens, error) {
	switch {
	case current != "old-password":
		return in.AuthTokens{}, user.ErrInvalidCredentials
	case next == current:
		return in.AuthTokens{}, user.ErrValidation
	}
	return tokens(), nil
}

func (f fakeAuth) PasswordResetEnabled() bool { return !f.resetOff }

func (fakeAuth) RequestReset(_ context.Context, email, locale string) error {
	if locale != "vi" && locale != "en" {
		return user.ErrValidation
	}
	return nil // same answer for known and unknown emails
}

func (fakeAuth) ResetPassword(_ context.Context, token, pw string) error {
	if token != "good-token" {
		return auth.ErrInvalidResetToken
	}
	if len(pw) < 8 {
		return user.ErrValidation
	}
	return nil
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

func newTestRouter() *gin.Engine { return newRouter(fakeAuth{}, true) }

func newRouter(a fakeAuth, registration bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	r := httpx.NewEngine(httpx.EngineOptions{Log: log})
	Routes(r.Group("/api/v1"), Deps{
		Log: log, Auth: a, RateLimiter: allowAll{},
		Cookie: CookieOptions{Secure: true}, LoginRateMax: 10, LoginRateSpan: time.Minute, RegistrationEnabled: registration,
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
