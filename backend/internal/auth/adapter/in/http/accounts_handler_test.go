package http

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"stock-analysis/backend/internal/platform/httpx"
)

func bearer(req *http.Request) { req.Header.Set("Authorization", "Bearer at-1") }

func TestRegister(t *testing.T) {
	r := newTestRouter()
	w := do(r, http.MethodPost, "/api/v1/auth/register", `{"email":"n@b.vn","password":"longenough","fullName":"N","role":"admin"}`, nil)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"accessToken":"at-1"`)
	assert.NotContains(t, w.Body.String(), "rt-1")
	assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	c := w.Result().Cookies()
	require.Len(t, c, 1)
	assert.True(t, c[0].HttpOnly)

	w = do(r, http.MethodPost, "/api/v1/auth/register", `{"email":"taken@b.vn","password":"longenough","fullName":"N"}`, nil)
	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), CodeEmailTaken)

	w = do(r, http.MethodPost, "/api/v1/auth/register", `{"email":"n@b.vn","password":"short","fullName":"N"}`, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), httpx.CodeValidation)

	w = do(r, http.MethodPost, "/api/v1/auth/register", `{"email":"n@b.vn"}`, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)

	big := `{"email":"n@b.vn","password":"longenough","fullName":"` + strings.Repeat("x", 5000) + `"}`
	assert.Equal(t, http.StatusBadRequest, do(r, http.MethodPost, "/api/v1/auth/register", big, nil).Code)
}

func TestRegistrationCanBeClosed(t *testing.T) {
	r := newRouter(fakeAuth{}, false)
	w := do(r, http.MethodPost, "/api/v1/auth/register", `{"email":"n@b.vn","password":"longenough","fullName":"N"}`, nil)
	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), CodeRegistrationOff)
	w = do(r, http.MethodGet, "/api/v1/auth/options", "", nil)
	assert.JSONEq(t, `{"registration":false,"passwordReset":true,"google":false}`, w.Body.String())
	w = do(newRouter(fakeAuth{resetOff: true}, true), http.MethodGet, "/api/v1/auth/options", "", nil)
	assert.JSONEq(t, `{"registration":true,"passwordReset":false,"google":false}`, w.Body.String())
}

func TestUpdateProfileAndMeAreNoStore(t *testing.T) {
	r := newTestRouter()
	w := do(r, http.MethodPatch, "/api/v1/auth/me", `{"fullName":"Zed"}`, bearer)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"fullName":"Zed"`)
	assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
	assert.Equal(t, http.StatusUnauthorized, do(r, http.MethodPatch, "/api/v1/auth/me", `{"fullName":"Zed"}`, nil).Code)
	assert.Equal(t, http.StatusBadRequest, do(r, http.MethodPatch, "/api/v1/auth/me", `{"fullName":"bad"}`, bearer).Code)

	w = do(r, http.MethodGet, "/api/v1/auth/me", "", bearer)
	assert.Equal(t, "no-store", w.Header().Get("Cache-Control"))
}

func TestChangePassword(t *testing.T) {
	r := newTestRouter()
	path := "/api/v1/auth/password"
	w := do(r, http.MethodPost, path, `{"currentPassword":"old-password","newPassword":"new-password"}`, bearer)
	require.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"accessToken"`)
	require.Len(t, w.Result().Cookies(), 1)

	// Wrong current password is 400, never 401 (the frontend refreshes on 401).
	w = do(r, http.MethodPost, path, `{"currentPassword":"nope","newPassword":"new-password"}`, bearer)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), CodeWrongPassword)

	w = do(r, http.MethodPost, path, `{"currentPassword":"old-password","newPassword":"old-password"}`, bearer)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), httpx.CodeValidation)

	assert.Equal(t, http.StatusUnauthorized, do(r, http.MethodPost, path, `{"currentPassword":"a","newPassword":"b"}`, nil).Code)
}

func TestForgotPassword(t *testing.T) {
	r := newTestRouter()
	path := "/api/v1/auth/password/forgot"
	a := do(r, http.MethodPost, path, `{"email":"known@b.vn","locale":"vi"}`, nil)
	b := do(r, http.MethodPost, path, `{"email":"unknown@b.vn","locale":"vi"}`, nil)
	assert.Equal(t, http.StatusNoContent, a.Code)
	assert.Equal(t, a.Code, b.Code)
	assert.Equal(t, a.Body.String(), b.Body.String())
	assert.Equal(t, http.StatusBadRequest, do(r, http.MethodPost, path, `{"email":"known@b.vn","locale":"fr"}`, nil).Code)
	assert.Equal(t, http.StatusBadRequest, do(r, http.MethodPost, path, `{"locale":"vi"}`, nil).Code)

	off := newRouter(fakeAuth{resetOff: true}, true)
	w := do(off, http.MethodPost, path, `not json`, nil)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code, "checked before the body")
	assert.Contains(t, w.Body.String(), CodeEmailNotConfigured)
}

func TestResetPassword(t *testing.T) {
	r := newTestRouter()
	path := "/api/v1/auth/password/reset"
	assert.Equal(t, http.StatusNoContent, do(r, http.MethodPost, path, `{"token":"good-token","password":"longenough"}`, nil).Code)
	w := do(r, http.MethodPost, path, `{"token":"used","password":"longenough"}`, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), CodeInvalidResetToken)
	w = do(r, http.MethodPost, path, `{"token":"good-token","password":"short"}`, nil)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), httpx.CodeValidation)
	w = do(newRouter(fakeAuth{resetOff: true}, true), http.MethodPost, path, `{"token":"good-token","password":"longenough"}`, nil)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
