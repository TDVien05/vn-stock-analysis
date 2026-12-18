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
	// UpdatePassword returns user.ErrNotFound for an unknown id.
	UpdatePassword(ctx context.Context, id, hash string, changedAt time.Time) error
	UpdateFullName(ctx context.Context, id, fullName string) (user.User, error)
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
	IssuedAt  time.Time // zero on sessions stored before this field existed
	ExpiresAt time.Time
}

// ErrSessionNotFound means the refresh token is unknown, expired or revoked.
var ErrSessionNotFound = errors.New("session not found")

// SessionStore keeps refresh-token sessions. Only a hash of the token is stored.
type SessionStore interface {
	Create(ctx context.Context, s Session, tokenHash string, ttl time.Duration) error
	// Consume returns the session for the token hash for rotation. The first use shortens the key to a
	// short grace window instead of deleting it, so a reload or second tab that still holds the old
	// cookie is not signed out. Uses inside the window succeed and never extend it.
	Consume(ctx context.Context, tokenHash string) (Session, error)
	Delete(ctx context.Context, tokenHash string) error
}

// Mailer sends plain text mail.
type Mailer interface {
	Configured() bool
	Send(ctx context.Context, to, subject, body string) error
}

// RateLimiter counts attempts per key inside a fixed window.
type RateLimiter interface {
	Allow(ctx context.Context, key string, limit int, window time.Duration) (bool, error)
}

// ErrResetNotFound means the reset token is unknown, expired or already used.
var ErrResetNotFound = errors.New("reset token not found")

// ResetStore keeps password reset tokens. Only a hash of the token is stored.
type ResetStore interface {
	Save(ctx context.Context, tokenHash, owner string, ttl time.Duration) error
	// Take returns the owner given to Save and deletes the token in one step (single use).
	Take(ctx context.Context, tokenHash string) (string, error)
}
