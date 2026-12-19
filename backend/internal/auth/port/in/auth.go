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

// AuthUseCase covers sign-up, sign-in, token refresh, sign-out and account changes.
type AuthUseCase interface {
	Register(ctx context.Context, email, password, fullName string) (AuthTokens, error)
	Login(ctx context.Context, email, password string) (AuthTokens, error)
	Refresh(ctx context.Context, refreshToken string) (AuthTokens, error)
	Logout(ctx context.Context, refreshToken string) error
	Me(ctx context.Context, userID string) (user.User, error)
	UpdateProfile(ctx context.Context, userID, fullName string) (user.User, error)
	// ChangePassword signs out every other device and returns tokens for this one.
	ChangePassword(ctx context.Context, userID, current, next string) (AuthTokens, error)
	// PasswordResetEnabled is false while no mail server is configured.
	PasswordResetEnabled() bool
	// RequestReset never says whether the email has an account; the mail is sent in the background.
	RequestReset(ctx context.Context, email, locale string) error
	ResetPassword(ctx context.Context, token, newPassword string) error
	VerifyAccessToken(token string) (AccessIdentity, error)
}

// AccessIdentity is who is calling, taken from a verified access token.
type AccessIdentity struct {
	UserID string
	Role   user.Role
}
