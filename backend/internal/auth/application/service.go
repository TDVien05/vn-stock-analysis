// Package application implements the sign-in use cases.
package application

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	user "stock-analysis/backend/internal/auth/domain"
	"stock-analysis/backend/internal/auth/port/in"
	"stock-analysis/backend/internal/auth/port/out"
)

// ErrInvalidRefreshToken means the refresh token is missing, expired or already used.
var ErrInvalidRefreshToken = errors.New("invalid refresh token")

// ErrInvalidAccessToken means the access token failed verification.
var ErrInvalidAccessToken = errors.New("invalid access token")

// dummyHash is compared against when the email is unknown, so both paths take similar time.
const dummyHash = "$2a$12$KpL7fkOD0p5orG3QCOPu8e/hyXe//ktisBnMI3QdS7w13fclWhh9e"

// Service implements in.AuthUseCase.
type Service struct {
	users      out.UserRepository
	sessions   out.SessionStore
	hasher     out.PasswordHasher
	tokens     out.TokenIssuer
	refreshTTL time.Duration
	now        func() time.Time
}

var _ in.AuthUseCase = (*Service)(nil)

// NewService wires the auth use cases.
func NewService(users out.UserRepository, sessions out.SessionStore, hasher out.PasswordHasher, tokens out.TokenIssuer, refreshTTL time.Duration) *Service {
	return &Service{users: users, sessions: sessions, hasher: hasher, tokens: tokens, refreshTTL: refreshTTL, now: time.Now}
}

// Login checks the credentials and opens a new session.
func (s *Service) Login(ctx context.Context, email, password string) (in.AuthTokens, error) {
	u, err := s.users.FindByEmail(ctx, user.NormalizeEmail(email))
	if errors.Is(err, user.ErrNotFound) {
		s.hasher.Compare(dummyHash, password)
		return in.AuthTokens{}, user.ErrInvalidCredentials
	}
	if err != nil {
		return in.AuthTokens{}, fmt.Errorf("find user: %w", err)
	}
	if !s.hasher.Compare(u.PasswordHash, password) {
		return in.AuthTokens{}, user.ErrInvalidCredentials
	}
	return s.openSession(ctx, u)
}

// Refresh rotates the refresh token: the old one is consumed and a new pair is issued.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (in.AuthTokens, error) {
	if refreshToken == "" {
		return in.AuthTokens{}, ErrInvalidRefreshToken
	}
	sess, err := s.sessions.Consume(ctx, hashToken(refreshToken))
	if errors.Is(err, out.ErrSessionNotFound) {
		return in.AuthTokens{}, ErrInvalidRefreshToken
	}
	if err != nil {
		return in.AuthTokens{}, fmt.Errorf("consume session: %w", err)
	}
	if !s.now().Before(sess.ExpiresAt) {
		return in.AuthTokens{}, ErrInvalidRefreshToken
	}
	u, err := s.users.FindByID(ctx, sess.UserID)
	if errors.Is(err, user.ErrNotFound) {
		return in.AuthTokens{}, ErrInvalidRefreshToken
	}
	if err != nil {
		return in.AuthTokens{}, fmt.Errorf("find user: %w", err)
	}
	return s.openSession(ctx, u)
}

// Logout revokes the session behind the refresh token. Unknown tokens are ignored.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	if err := s.sessions.Delete(ctx, hashToken(refreshToken)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}

// Me returns the current user.
func (s *Service) Me(ctx context.Context, userID string) (user.User, error) {
	return s.users.FindByID(ctx, userID)
}

// VerifyAccessToken checks an access token and returns the caller.
func (s *Service) VerifyAccessToken(token string) (in.AccessIdentity, error) {
	c, err := s.tokens.Verify(token)
	if err != nil {
		return in.AccessIdentity{}, ErrInvalidAccessToken
	}
	return in.AccessIdentity{UserID: c.UserID, Role: c.Role}, nil
}

func (s *Service) openSession(ctx context.Context, u user.User) (in.AuthTokens, error) {
	access, accessExp, err := s.tokens.Issue(out.AccessClaims{UserID: u.ID, Role: u.Role})
	if err != nil {
		return in.AuthTokens{}, fmt.Errorf("issue access token: %w", err)
	}
	refresh, err := randomToken()
	if err != nil {
		return in.AuthTokens{}, err
	}
	sessID, err := randomID()
	if err != nil {
		return in.AuthTokens{}, err
	}
	refreshExp := s.now().Add(s.refreshTTL)
	sess := out.Session{ID: sessID, UserID: u.ID, ExpiresAt: refreshExp}
	if err := s.sessions.Create(ctx, sess, hashToken(refresh), s.refreshTTL); err != nil {
		return in.AuthTokens{}, fmt.Errorf("create session: %w", err)
	}
	return in.AuthTokens{
		AccessToken:      access,
		AccessExpiresAt:  accessExp,
		RefreshToken:     refresh,
		RefreshExpiresAt: refreshExp,
		User:             u,
	}, nil
}

func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func randomID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate id: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// hashToken stores refresh tokens as SHA-256 so a Redis leak does not leak live tokens.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
