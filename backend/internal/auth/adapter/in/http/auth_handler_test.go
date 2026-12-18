package http

import (
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"net/http"
	"stock-analysis/backend/internal/platform/httpx"
	"testing"
)

func TestLoginSetsHttpOnlyCookie(t *testing.T) {
	w := do(newTestRouter(), http.MethodPost, "/api/v1/auth/login", `{"email":"a@b.vn","password":"pw"}`, nil)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"accessToken":"at-1"`)
	assert.NotContains(t, w.Body.String(), "rt-1", "refresh token must only travel in the cookie")
	c := w.Result().Cookies()
	require.Len(t, c, 1)
	assert.Equal(t, RefreshCookieName, c[0].Name)
	assert.True(t, c[0].HttpOnly)
	assert.True(t, c[0].Secure)
}

func TestLoginErrors(t *testing.T) {
	r := newTestRouter()
	w := do(r, http.MethodPost, "/api/v1/auth/login", `{"email":"a@b.vn","password":"bad"}`, nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Contains(t, w.Body.String(), httpx.CodeInvalidCredentials)

	w = do(r, http.MethodPost, "/api/v1/auth/login", `{"email":"not-an-email","password":"pw"}`, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), httpx.CodeValidation)
}

func TestRefreshAndMe(t *testing.T) {
	r := newTestRouter()
	w := do(r, http.MethodPost, "/api/v1/auth/refresh", "", func(req *http.Request) {
		req.AddCookie(&http.Cookie{Name: RefreshCookieName, Value: "rt-1"})
	})
	assert.Equal(t, http.StatusOK, w.Code)

	w = do(r, http.MethodPost, "/api/v1/auth/refresh", "", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)

	w = do(r, http.MethodGet, "/api/v1/auth/me", "", func(req *http.Request) { req.Header.Set("Authorization", "Bearer at-1") })
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"email":"a@b.vn"`)

	w = do(r, http.MethodGet, "/api/v1/auth/me", "", nil)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestLogoutClearsCookie(t *testing.T) {
	w := do(newTestRouter(), http.MethodPost, "/api/v1/auth/logout", "", nil)
	assert.Equal(t, http.StatusNoContent, w.Code)
	c := w.Result().Cookies()
	require.Len(t, c, 1)
	assert.Equal(t, -1, c[0].MaxAge)
}
