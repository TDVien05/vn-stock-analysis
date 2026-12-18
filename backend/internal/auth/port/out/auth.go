// Package out declares driven ports: what the application needs from the outside.
package out

import (
	"context"
	"errors"
	"time"

	user "stock-analysis/backend/internal/auth/domain"
)

// UserRepository stores users.
type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (user.User, error)
	FindByID(ctx context.Context, id string) (user.User, error)
	Create(ctx context.Context, u user.User) (user.User, error)
}

// PasswordHasher hashes and checks passwords.
type PasswordHasher interface {
	Hash(password string) (string, error)
	Compare(hash, password string) bool
}

// AccessClaims is what an access token carries.
type AccessClaims struct {
	UserID string
	Role   user.Role
}

// TokenIssuer signs and verifies short-lived access tokens.
type TokenIssuer interface {
	Issue(claims AccessClaims) (token string, expiresAt time.Time, err error)
	Verify(token string) (AccessClaims, error)
}

// Session is one refresh-token login on one device.
type Session struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
}

// ErrSessionNotFound means the refresh token is unknown, expired or revoked.
var ErrSessionNotFound = errors.New("session not found")

// SessionStore keeps refresh-token sessions. Only a hash of the token is stored.
type SessionStore interface {
	Create(ctx context.Context, s Session, tokenHash string, ttl time.Duration) error
	// Consume returns the session for the token hash and deletes it (one-time use, for rotation).
	Consume(ctx context.Context, tokenHash string) (Session, error)
	Delete(ctx context.Context, tokenHash string) error
}
