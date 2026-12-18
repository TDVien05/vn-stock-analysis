package http

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	user "stock-analysis/backend/internal/auth/domain"
	"stock-analysis/backend/internal/auth/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

const ctxIdentity = "identity"

// RequireAuth checks the Bearer access token and stores the caller in the context.
func RequireAuth(a in.AuthUseCase) gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		token, ok := strings.CutPrefix(h, "Bearer ")
		if !ok || token == "" {
			httpx.AbortError(c, http.StatusUnauthorized, httpx.CodeUnauthorized, "missing access token")
			return
		}
		id, err := a.VerifyAccessToken(token)
		if err != nil {
			httpx.AbortError(c, http.StatusUnauthorized, httpx.CodeUnauthorized, "invalid access token")
			return
		}
		c.Set(ctxIdentity, id)
		c.Next()
	}
}

func identity(c *gin.Context) in.AccessIdentity {
	id, _ := c.Get(ctxIdentity)
	v, _ := id.(in.AccessIdentity)
	return v
}

// UserID returns the caller's id after RequireAuth ran. Other features take it as a function, so they
// do not import the auth feature.
func UserID(c *gin.Context) string { return identity(c).UserID }

// IsAdmin tells whether the caller (after RequireAuth) has the admin role.
func IsAdmin(c *gin.Context) bool { return identity(c).Role == user.RoleAdmin }

// RequireAdmin rejects callers who are not admins. Put it after RequireAuth. Only the token's role is
// checked here; the token is short-lived, so a demoted admin loses access within its TTL.
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if identity(c).Role != user.RoleAdmin {
			httpx.AbortError(c, http.StatusForbidden, httpx.CodeForbidden, "admin only")
			return
		}
		c.Next()
	}
}
