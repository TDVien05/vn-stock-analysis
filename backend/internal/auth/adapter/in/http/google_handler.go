package http

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"

	auth "stock-analysis/backend/internal/auth/application"
	"stock-analysis/backend/internal/auth/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

const (
	googleCookieName = "google_oauth_state"
	googleCookiePath = "/api/v1/auth/google"
	googleCookieAge  = 10 * 60 // as long as the state lives in Redis
)

// Error codes the login page understands (?error=...).
const (
	loginErrUnavailable        = "google_unavailable"
	loginErrFailed             = "google_failed"
	loginErrDenied             = "google_denied"
	loginErrRegistrationClosed = "registration_closed"
)

// GoogleStart handles GET /auth/google/start?locale=vi|en: sets the state cookie and sends the browser to Google.
func (h *AuthHandler) GoogleStart(c *gin.Context) {
	locale := pickLocale(c.Query("locale"))
	if h.google == nil {
		redirectLogin(c, locale, loginErrUnavailable)
		return
	}
	res, err := h.google.GoogleStart(c.Request.Context(), locale)
	if err != nil {
		h.log.ErrorContext(c.Request.Context(), "google start failed", "class", auth.GoogleErrorClass(err), "request_id", httpx.RequestIDOf(c))
		redirectLogin(c, locale, loginErrFailed)
		return
	}
	h.setGoogleCookie(c, res.State, googleCookieAge)
	c.Redirect(http.StatusFound, res.AuthURL) // built by the adapter from fixed Google endpoints
}

// GoogleCallback handles GET /auth/google/callback. Every outcome is a 302 to a path on this site.
func (h *AuthHandler) GoogleCallback(c *gin.Context) {
	cookie, _ := c.Cookie(googleCookieName)
	h.setGoogleCookie(c, "", -1) // always, whatever happens next
	if h.google == nil {
		redirectLogin(c, "vi", loginErrUnavailable)
		return
	}
	state := c.Query("state")
	if cookie == "" || state == "" || subtle.ConstantTimeCompare([]byte(cookie), []byte(state)) != 1 {
		h.logGoogle(c, auth.ErrGoogleState)
		redirectLogin(c, "vi", loginErrFailed)
		return
	}
	res, err := h.google.GoogleCallback(c.Request.Context(), in.GoogleCallbackInput{
		State: state, Code: c.Query("code"), ProviderError: c.Query("error"),
	})
	locale := pickLocale(res.Locale)
	if err != nil {
		h.logGoogle(c, err)
		switch {
		case errors.Is(err, auth.ErrGoogleDenied):
			redirectLogin(c, locale, loginErrDenied)
		case errors.Is(err, auth.ErrGoogleRegistrationClosed):
			redirectLogin(c, locale, loginErrRegistrationClosed)
		default:
			redirectLogin(c, locale, loginErrFailed)
		}
		return
	}
	h.setCookie(c, res.Tokens.RefreshToken, int(time.Until(res.Tokens.RefreshExpiresAt).Seconds()))
	c.Redirect(http.StatusFound, "/"+locale+"/dashboard")
}

// logGoogle logs the failure class only: never the code, tokens or email.
func (h *AuthHandler) logGoogle(c *gin.Context, err error) {
	h.log.WarnContext(c.Request.Context(), "google sign-in failed", "class", auth.GoogleErrorClass(err), "request_id", httpx.RequestIDOf(c))
}

func (h *AuthHandler) setGoogleCookie(c *gin.Context, value string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     googleCookieName,
		Value:    value,
		Path:     googleCookiePath,
		Domain:   h.cookie.Domain,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   h.cookie.Secure,
		SameSite: http.SameSiteLaxMode, // the callback is a top-level GET from Google
	})
}

// pickLocale allows only the two site locales, so a redirect can never be steered elsewhere.
func pickLocale(l string) string {
	if l == "en" {
		return "en"
	}
	return "vi"
}

func redirectLogin(c *gin.Context, locale, code string) {
	c.Redirect(http.StatusFound, "/"+pickLocale(locale)+"/login?error="+url.QueryEscape(code))
}
