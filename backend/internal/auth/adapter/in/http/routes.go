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
}

// Routes registers /auth on the API group.
func Routes(v1 *gin.RouterGroup, d Deps) {
	h := NewAuthHandler(d.Auth, d.Cookie, d.Log)
	a := v1.Group("/auth")
	a.POST("/login", httpx.RateLimit(d.RateLimiter, "login", d.LoginRateMax, d.LoginRateSpan, d.Log), h.Login)
	a.POST("/refresh", h.Refresh)
	a.POST("/logout", h.Logout)
	a.GET("/me", RequireAuth(d.Auth), h.Me)
}
