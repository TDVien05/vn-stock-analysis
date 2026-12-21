package http

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"

	"stock-analysis/backend/internal/auth/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

// Deps is what the auth routes need.
type Deps struct {
	Log           *slog.Logger
	Auth          in.AuthUseCase
	RateLimiter   httpx.RateLimiter
	Cookie        CookieOptions
	LoginRateMax  int
	LoginRateSpan time.Duration
	// RegistrationEnabled is false when sign-up is closed (REGISTRATION_ENABLED=false).
	RegistrationEnabled bool
	// Google is nil when GOOGLE_CLIENT_ID is not set.
	Google in.GoogleSignIn
}

// Routes registers /auth on the API group.
func Routes(v1 *gin.RouterGroup, d Deps) {
	h := NewAuthHandler(d.Auth, d.Cookie, d.Log)
	h.registration = d.RegistrationEnabled
	h.google = d.Google
	a := v1.Group("/auth", httpx.LimitBody(httpx.MaxJSONBody), func(c *gin.Context) { c.Header("Cache-Control", "no-store") })
	limit := func(name string) gin.HandlerFunc {
		return httpx.RateLimit(d.RateLimiter, name, d.LoginRateMax, d.LoginRateSpan, d.Log)
	}
	// Google routes are full-page navigations: a refused one goes back to the login page, not to raw JSON.
	limitPage := func(name, locale string) gin.HandlerFunc {
		return httpx.RateLimitWith(d.RateLimiter, name, d.LoginRateMax, d.LoginRateSpan, d.Log, func(c *gin.Context) {
			l := locale
			if l == "" {
				l = c.Query("locale")
			}
			redirectLogin(c, l, loginErrFailed)
			c.Abort()
		})
	}
	a.GET("/options", h.Options)
	a.POST("/login", limit("login"), h.Login)
	a.POST("/register", limit("register"), h.Register)
	a.GET("/google/start", limitPage("google-start", ""), h.GoogleStart)
	a.GET("/google/callback", limitPage("google-callback", "vi"), h.GoogleCallback)
	a.POST("/password/forgot", limit("pw-forgot"), h.ForgotPassword)
	a.POST("/password/reset", limit("pw-reset"), h.ResetPassword)
	a.POST("/password", RequireAuth(d.Auth), limit("pw-change"), h.ChangePassword)
	a.PATCH("/me", RequireAuth(d.Auth), h.UpdateProfile)
	a.POST("/refresh", h.Refresh)
	a.POST("/logout", h.Logout)
	a.GET("/me", RequireAuth(d.Auth), h.Me)
}
