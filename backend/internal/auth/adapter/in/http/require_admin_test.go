package http

import (
	"net/http"
	"testing"

	"github.com/gin-gonic/gin"

	user "stock-analysis/backend/internal/auth/domain"
	"stock-analysis/backend/internal/auth/port/in"
)

// roleAuth verifies one fixed token per role.
type roleAuth struct{ fakeAuth }

func (roleAuth) VerifyAccessToken(t string) (in.AccessIdentity, error) {
	switch t {
	case "user-token":
		return in.AccessIdentity{UserID: "u1", Role: user.RoleUser}, nil
	case "admin-token":
		return in.AccessIdentity{UserID: "a1", Role: user.RoleAdmin}, nil
	}
	return in.AccessIdentity{}, http.ErrNoCookie
}

func TestRequireAdminOnlyLetsAdminsThrough(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/x", RequireAuth(roleAuth{}), RequireAdmin(), func(c *gin.Context) { c.String(200, UserID(c)) })

	cases := map[string]struct {
		token string
		want  int
	}{"no token": {"", 401}, "bad token": {"nope", 401}, "plain user": {"user-token", 403}, "admin": {"admin-token", 200}}
	for name, c := range cases {
		w := do(r, "GET", "/x", "", func(req *http.Request) {
			if c.token != "" {
				req.Header.Set("Authorization", "Bearer "+c.token)
			}
		})
		if w.Code != c.want {
			t.Errorf("%s: %d, want %d", name, w.Code, c.want)
		}
	}
}
