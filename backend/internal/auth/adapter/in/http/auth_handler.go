package http

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	auth "stock-analysis/backend/internal/auth/application"
	user "stock-analysis/backend/internal/auth/domain"
	"stock-analysis/backend/internal/auth/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

// RefreshCookieName is the httpOnly cookie holding the refresh token.
const RefreshCookieName = "refresh_token"

// CookieOptions controls how the refresh cookie is set.
type CookieOptions struct {
	Secure bool
	Domain string
}

// AuthHandler serves /auth endpoints.
type AuthHandler struct {
	auth   in.AuthUseCase
	cookie CookieOptions
	log    *slog.Logger
	// registration is set by Routes.
	registration bool
	// google is nil while Sign in with Google is off; set by Routes.
	google in.GoogleSignIn
}

// Error codes of the account routes.
const (
	CodeEmailTaken         = "email_taken"
	CodeWrongPassword      = "wrong_password"
	CodeRegistrationOff    = "registration_disabled"
	CodeInvalidResetToken  = "invalid_reset_token"
	CodeEmailNotConfigured = "email_not_configured"
	maxAccountBody         = 4 << 10
)

// NewAuthHandler builds the handler.
func NewAuthHandler(a in.AuthUseCase, cookie CookieOptions, log *slog.Logger) *AuthHandler {
	return &AuthHandler{auth: a, cookie: cookie, log: log}
}

// Login handles POST /auth/login.
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid request body")
		return
	}
	tokens, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	if errors.Is(err, user.ErrInvalidCredentials) {
		httpx.AbortError(c, http.StatusUnauthorized, httpx.CodeInvalidCredentials, "invalid email or password")
		return
	}
	if err != nil {
		h.internal(c, "login failed", err)
		return
	}
	h.writeTokens(c, tokens)
}

// Refresh handles POST /auth/refresh using the refresh cookie.
func (h *AuthHandler) Refresh(c *gin.Context) {
	token, _ := c.Cookie(RefreshCookieName)
	tokens, err := h.auth.Refresh(c.Request.Context(), token)
	if errors.Is(err, auth.ErrInvalidRefreshToken) {
		h.clearCookie(c)
		httpx.AbortError(c, http.StatusUnauthorized, httpx.CodeUnauthorized, "session expired")
		return
	}
	if err != nil {
		h.internal(c, "refresh failed", err)
		return
	}
	h.writeTokens(c, tokens)
}

// Logout handles POST /auth/logout. Always succeeds and clears the cookie.
func (h *AuthHandler) Logout(c *gin.Context) {
	token, _ := c.Cookie(RefreshCookieName)
	if err := h.auth.Logout(c.Request.Context(), token); err != nil {
		h.log.ErrorContext(c.Request.Context(), "logout failed", "err", err, "request_id", httpx.RequestIDOf(c))
	}
	h.clearCookie(c)
	c.Status(http.StatusNoContent)
}

// Me handles GET /auth/me (requires a valid access token).
func (h *AuthHandler) Me(c *gin.Context) {
	id := identity(c)
	u, err := h.auth.Me(c.Request.Context(), id.UserID)
	if errors.Is(err, user.ErrNotFound) {
		httpx.AbortError(c, http.StatusUnauthorized, httpx.CodeUnauthorized, "user no longer exists")
		return
	}
	if err != nil {
		h.internal(c, "load user failed", err)
		return
	}
	c.JSON(http.StatusOK, toUserResponse(u))
}

func (h *AuthHandler) writeTokens(c *gin.Context, t in.AuthTokens) {
	h.setCookie(c, t.RefreshToken, int(time.Until(t.RefreshExpiresAt).Seconds()))
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, authResponse{
		AccessToken: t.AccessToken,
		TokenType:   "Bearer",
		ExpiresAt:   t.AccessExpiresAt.UTC(),
		User:        toUserResponse(t.User),
	})
}

// Path "/" so the frontend proxy (middleware) can see that a session exists; httpOnly keeps JS out.
func (h *AuthHandler) setCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     RefreshCookieName,
		Value:    value,
		Path:     "/",
		Domain:   h.cookie.Domain,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cookie.Secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *AuthHandler) clearCookie(c *gin.Context) { h.setCookie(c, "", -1) }

func (h *AuthHandler) internal(c *gin.Context, msg string, err error) {
	h.log.ErrorContext(c.Request.Context(), msg, "err", err, "request_id", httpx.RequestIDOf(c))
	httpx.AbortError(c, http.StatusInternalServerError, httpx.CodeInternal, "internal error")
}

// bind reads a small JSON body; on failure it answers 400 and returns false.
func (h *AuthHandler) bind(c *gin.Context, req any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAccountBody)
	if err := c.ShouldBindJSON(req); err != nil {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid request body")
		return false
	}
	return true
}

// fail maps the errors the account use cases return; anything else is a 500.
func (h *AuthHandler) fail(c *gin.Context, msg string, err error) {
	switch {
	case errors.Is(err, user.ErrValidation):
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, err.Error())
	case errors.Is(err, user.ErrEmailTaken):
		httpx.AbortError(c, http.StatusConflict, CodeEmailTaken, "email already registered")
	case errors.Is(err, auth.ErrInvalidResetToken):
		httpx.AbortError(c, http.StatusBadRequest, CodeInvalidResetToken, "invalid or expired reset link")
	case errors.Is(err, auth.ErrEmailNotConfigured):
		httpx.AbortError(c, http.StatusServiceUnavailable, CodeEmailNotConfigured, "email is not configured")
	case errors.Is(err, user.ErrNotFound):
		httpx.AbortError(c, http.StatusUnauthorized, httpx.CodeUnauthorized, "user no longer exists")
	default:
		h.internal(c, msg, err)
	}
}

// Options handles GET /auth/options: what the sign-in pages may offer.
func (h *AuthHandler) Options(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"registration": h.registration, "passwordReset": h.auth.PasswordResetEnabled(), "google": h.google != nil})
}

// Register handles POST /auth/register.
func (h *AuthHandler) Register(c *gin.Context) {
	if !h.registration {
		httpx.AbortError(c, http.StatusForbidden, CodeRegistrationOff, "registration is closed")
		return
	}
	var req registerRequest
	if !h.bind(c, &req) {
		return
	}
	tokens, err := h.auth.Register(c.Request.Context(), req.Email, req.Password, req.FullName)
	if err != nil {
		h.fail(c, "register failed", err)
		return
	}
	h.writeTokens(c, tokens)
}

// UpdateProfile handles PATCH /auth/me.
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	var req profileRequest
	if !h.bind(c, &req) {
		return
	}
	u, err := h.auth.UpdateProfile(c.Request.Context(), identity(c).UserID, req.FullName)
	if err != nil {
		h.fail(c, "update profile failed", err)
		return
	}
	c.JSON(http.StatusOK, toUserResponse(u))
}

// ChangePassword handles POST /auth/password. A wrong current password is 400, not 401: the frontend
// refreshes its token on 401.
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req changePasswordRequest
	if !h.bind(c, &req) {
		return
	}
	tokens, err := h.auth.ChangePassword(c.Request.Context(), identity(c).UserID, req.CurrentPassword, req.NewPassword)
	if errors.Is(err, user.ErrInvalidCredentials) {
		httpx.AbortError(c, http.StatusBadRequest, CodeWrongPassword, "current password is wrong")
		return
	}
	if err != nil {
		h.fail(c, "change password failed", err)
		return
	}
	h.writeTokens(c, tokens)
}

// ForgotPassword handles POST /auth/password/forgot: the same 204 whether or not the account exists.
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	if !h.auth.PasswordResetEnabled() {
		h.fail(c, "", auth.ErrEmailNotConfigured)
		return
	}
	var req forgotRequest
	if !h.bind(c, &req) {
		return
	}
	if err := h.auth.RequestReset(c.Request.Context(), req.Email, req.Locale); err != nil {
		h.fail(c, "password reset request failed", err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ResetPassword handles POST /auth/password/reset.
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	if !h.auth.PasswordResetEnabled() {
		h.fail(c, "", auth.ErrEmailNotConfigured)
		return
	}
	var req resetRequest
	if !h.bind(c, &req) {
		return
	}
	if err := h.auth.ResetPassword(c.Request.Context(), req.Token, req.Password); err != nil {
		h.fail(c, "password reset failed", err)
		return
	}
	c.Status(http.StatusNoContent)
}
