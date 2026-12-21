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
	"log/slog"
	"strings"
	"time"

	user "stock-analysis/backend/internal/auth/domain"
	"stock-analysis/backend/internal/auth/port/in"
	"stock-analysis/backend/internal/auth/port/out"
)

// ErrInvalidRefreshToken means the refresh token is missing, expired or already used.
var ErrInvalidRefreshToken = errors.New("invalid refresh token")

// ErrInvalidAccessToken means the access token failed verification.
var ErrInvalidAccessToken = errors.New("invalid access token")

// ErrEmailNotConfigured means password reset needs a mail server and none is set up.
var ErrEmailNotConfigured = errors.New("email is not configured")

// ErrInvalidResetToken means the reset token is unknown, expired or already used.
var ErrInvalidResetToken = errors.New("invalid reset token")

// Password reset limits.
const (
	resetTTL        = 30 * time.Minute
	resetMailMax    = 3 // mails per email address per resetMailWindow
	resetMailWindow = time.Hour
	resetJobTimeout = 30 * time.Second
)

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
	reset      *ResetDeps
	google     *GoogleDeps
	spawn      func(func()) // runs background work; tests make it synchronous
}

// ResetDeps is what password reset needs; without it the feature is off.
type ResetDeps struct {
	Mailer  out.Mailer
	Tokens  out.ResetStore
	Limiter out.RateLimiter
	AppURL  string // base URL of the web app, for the link in the mail
	Log     *slog.Logger
}

var _ in.AuthUseCase = (*Service)(nil)

// NewService wires the auth use cases.
func NewService(users out.UserRepository, sessions out.SessionStore, hasher out.PasswordHasher, tokens out.TokenIssuer, refreshTTL time.Duration) *Service {
	return &Service{users: users, sessions: sessions, hasher: hasher, tokens: tokens, refreshTTL: refreshTTL, now: time.Now,
		spawn: func(f func()) { go f() }}
}

// WithReset turns on password reset by email.
func (s *Service) WithReset(d ResetDeps) *Service {
	if d.Log == nil {
		d.Log = slog.Default()
	}
	d.AppURL = strings.TrimRight(d.AppURL, "/")
	s.reset = &d
	return s
}

// Register creates a normal user account and signs it in. The role is never taken from the caller.
func (s *Service) Register(ctx context.Context, email, password, fullName string) (in.AuthTokens, error) {
	email = user.NormalizeEmail(email)
	if err := user.ValidateEmail(email); err != nil {
		return in.AuthTokens{}, err
	}
	if err := user.ValidatePassword(password); err != nil {
		return in.AuthTokens{}, err
	}
	name, err := user.NormalizeName(fullName)
	if err != nil {
		return in.AuthTokens{}, err
	}
	hash, err := s.hasher.Hash(password)
	if err != nil {
		return in.AuthTokens{}, fmt.Errorf("hash password: %w", err)
	}
	u, err := s.users.Create(ctx, user.User{Email: email, PasswordHash: hash, FullName: name, Role: user.RoleUser})
	if err != nil {
		return in.AuthTokens{}, err // ErrEmailTaken comes from the unique index, so two sign-ups cannot race
	}
	return s.openSession(ctx, u)
}

// UpdateProfile changes the display name.
func (s *Service) UpdateProfile(ctx context.Context, userID, fullName string) (user.User, error) {
	name, err := user.NormalizeName(fullName)
	if err != nil {
		return user.User{}, err
	}
	return s.users.UpdateFullName(ctx, userID, name)
}

// ChangePassword checks the current password, stores the new one and revokes every older session.
// The caller gets a new session, so this device stays signed in.
func (s *Service) ChangePassword(ctx context.Context, userID, current, next string) (in.AuthTokens, error) {
	if err := user.ValidatePassword(next); err != nil {
		return in.AuthTokens{}, err
	}
	u, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return in.AuthTokens{}, err
	}
	if !u.HasPassword() {
		return in.AuthTokens{}, fmt.Errorf("%w: this account has no password yet; set one with \"Forgot password\"", user.ErrValidation)
	}
	if !s.hasher.Compare(u.PasswordHash, current) {
		return in.AuthTokens{}, user.ErrInvalidCredentials
	}
	if next == current {
		return in.AuthTokens{}, fmt.Errorf("%w: new password must differ from the current one", user.ErrValidation)
	}
	if u.PasswordHash, err = s.hasher.Hash(next); err != nil {
		return in.AuthTokens{}, fmt.Errorf("hash password: %w", err)
	}
	// Postgres keeps microseconds: truncating here keeps changedAt <= the new session's IssuedAt.
	u.PasswordChangedAt = s.now().UTC().Truncate(time.Microsecond)
	if err := s.users.UpdatePassword(ctx, u.ID, u.PasswordHash, u.PasswordChangedAt); err != nil {
		return in.AuthTokens{}, err
	}
	return s.openSession(ctx, u)
}

// PasswordResetEnabled reports whether reset mail can be sent.
func (s *Service) PasswordResetEnabled() bool { return s.reset != nil && s.reset.Mailer.Configured() }

// RequestReset returns nil for every well-formed request, whether or not the email has an account:
// the lookup, the rate limit and the mail all run in the background.
func (s *Service) RequestReset(_ context.Context, email, locale string) error {
	if !s.PasswordResetEnabled() {
		return ErrEmailNotConfigured
	}
	email = user.NormalizeEmail(email)
	if err := user.ValidateEmail(email); err != nil {
		return err
	}
	if locale != "vi" && locale != "en" {
		return fmt.Errorf("%w: locale must be vi or en", user.ErrValidation)
	}
	s.spawn(func() {
		defer func() {
			if r := recover(); r != nil {
				s.reset.Log.Error("password reset job panicked", "panic", fmt.Sprint(r))
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), resetJobTimeout)
		defer cancel()
		if err := s.sendReset(ctx, email, locale); err != nil {
			s.reset.Log.Warn("password reset mail not sent", "err", err)
		}
	})
	return nil
}

func (s *Service) sendReset(ctx context.Context, email, locale string) error {
	ok, err := s.reset.Limiter.Allow(ctx, "pwreset-mail:"+hashToken(email), resetMailMax, resetMailWindow)
	if err != nil || !ok {
		return err // over the limit: drop quietly
	}
	u, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, user.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}
	token, err := randomToken()
	if err != nil {
		return err
	}
	if err := s.reset.Tokens.Save(ctx, hashToken(token), resetOwner(u), resetTTL); err != nil {
		return fmt.Errorf("save reset token: %w", err)
	}
	// The token sits in the URL fragment, so it never reaches a server log.
	link := s.reset.AppURL + "/" + locale + "/reset-password#token=" + token
	subject, body := resetMail(locale, link)
	return s.reset.Mailer.Send(ctx, u.Email, subject, body)
}

func resetMail(locale, link string) (subject, body string) {
	if locale == "vi" {
		return "Đặt lại mật khẩu",
			"Bạn (hoặc ai đó) đã yêu cầu đặt lại mật khẩu.\n\nMở liên kết sau trong 30 phút để đặt mật khẩu mới:\n" + link +
				"\n\nNếu không phải bạn, hãy bỏ qua thư này; mật khẩu sẽ không đổi.\n"
	}
	return "Reset your password",
		"You (or someone else) asked to reset your password.\n\nOpen this link within 30 minutes to choose a new one:\n" + link +
			"\n\nIf this was not you, ignore this email; your password stays the same.\n"
}

// ResetPassword sets a new password with a reset token. The password is checked before the token is
// used up, so a weak password does not burn the link. Every session is revoked.
func (s *Service) ResetPassword(ctx context.Context, token, newPassword string) error {
	if !s.PasswordResetEnabled() {
		return ErrEmailNotConfigured
	}
	if err := user.ValidatePassword(newPassword); err != nil {
		return err
	}
	if token == "" {
		return ErrInvalidResetToken
	}
	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	owner, err := s.reset.Tokens.Take(ctx, hashToken(token))
	if errors.Is(err, out.ErrResetNotFound) {
		return ErrInvalidResetToken
	}
	if err != nil {
		return fmt.Errorf("take reset token: %w", err)
	}
	id, _, _ := strings.Cut(owner, "|")
	u, err := s.users.FindByID(ctx, id)
	if errors.Is(err, user.ErrNotFound) {
		return ErrInvalidResetToken
	}
	if err != nil {
		return fmt.Errorf("find user: %w", err)
	}
	if owner != resetOwner(u) {
		return ErrInvalidResetToken
	}
	at := s.now().UTC().Truncate(time.Microsecond)
	if err := s.users.UpdatePassword(ctx, id, hash, at); err != nil {
		return err
	}
	// The link went to the mailbox, so the address is proven.
	return s.users.MarkEmailVerified(ctx, id, at)
}

// resetOwner ties a reset token to the password it replaces, so any password change also kills every
// older link.
func resetOwner(u user.User) string { return u.ID + "|" + hashToken(u.PasswordHash) }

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
	if !u.HasPassword() { // made through Google: keep the same answer and time as a wrong password
		s.hasher.Compare(dummyHash, password)
		return in.AuthTokens{}, user.ErrInvalidCredentials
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
	issued := sess.IssuedAt
	if issued.IsZero() { // stored before IssuedAt existed
		issued = sess.ExpiresAt.Add(-s.refreshTTL)
	}
	if issued.Before(u.PasswordChangedAt) {
		return in.AuthTokens{}, ErrInvalidRefreshToken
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
	issued := s.now()
	refreshExp := issued.Add(s.refreshTTL)
	sess := out.Session{ID: sessID, UserID: u.ID, IssuedAt: issued, ExpiresAt: refreshExp}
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
