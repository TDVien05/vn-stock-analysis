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
}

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
