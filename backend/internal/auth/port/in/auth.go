// Package in declares driving ports: the use cases adapters may call.
package in

import (
	"context"
	"time"

	user "stock-analysis/backend/internal/auth/domain"
)

// AuthTokens is the result of a login or refresh.
type AuthTokens struct {
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
	User             user.User
}

// AuthUseCase covers sign-in, token refresh and sign-out.
type AuthUseCase interface {
	Login(ctx context.Context, email, password string) (AuthTokens, error)
	Refresh(ctx context.Context, refreshToken string) (AuthTokens, error)
	Logout(ctx context.Context, refreshToken string) error
	Me(ctx context.Context, userID string) (user.User, error)
	VerifyAccessToken(token string) (AccessIdentity, error)
}

// AccessIdentity is who is calling, taken from a verified access token.
type AccessIdentity struct {
	UserID string
	Role   user.Role
}
