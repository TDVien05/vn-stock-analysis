package application

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	user "stock-analysis/backend/internal/auth/domain"
	"stock-analysis/backend/internal/auth/port/in"
	"stock-analysis/backend/internal/auth/port/out"
)

// Failures of Sign in with Google. Their text never holds a code, token or email.
var (
	ErrGoogleOff                = errors.New("google sign-in is not configured")
	ErrGoogleState              = errors.New("google state is missing, unknown or already used")
	ErrGoogleDenied             = errors.New("google sign-in was cancelled")
	ErrGoogleExchange           = errors.New("google code exchange failed")
	ErrGoogleClaims             = errors.New("google id_token claims rejected")
	ErrGoogleEmailUnverified    = errors.New("google email is not verified")
	ErrGoogleAccountConflict    = errors.New("email belongs to another google account")
	ErrGoogleRegistrationClosed = errors.New("registration is closed")
)

// GoogleErrorClass names a failure for logs (class only, nothing from the request).
func GoogleErrorClass(err error) string {
	for _, c := range []struct {
		err   error
		class string
	}{
		{ErrGoogleOff, "off"}, {ErrGoogleState, "state"}, {ErrGoogleDenied, "denied"}, {ErrGoogleExchange, "exchange"},
		{ErrGoogleClaims, "claims"}, {ErrGoogleEmailUnverified, "email_unverified"},
		{ErrGoogleAccountConflict, "account_conflict"}, {ErrGoogleRegistrationClosed, "registration_closed"},
	} {
		if errors.Is(err, c.err) {
			return c.class
		}
	}
	return "internal"
}

const googleStateTTL = 10 * time.Minute

// GoogleDeps turns on Sign in with Google.
type GoogleDeps struct {
	Client              out.GoogleClient
	States              out.GoogleStateStore
	ClientID            string
	RegistrationEnabled bool // false: Google cannot create new accounts
}

var _ in.GoogleSignIn = (*Service)(nil)

// WithGoogle turns on Sign in with Google.
func (s *Service) WithGoogle(d GoogleDeps) *Service {
	s.google = &d
	return s
}

// GoogleEnabled reports whether Sign in with Google is configured.
func (s *Service) GoogleEnabled() bool { return s.google != nil }

// GoogleStart makes the state, nonce and PKCE verifier, keeps them for the callback and returns the
// Google URL. The state is returned so the handler can put it in a cookie.
func (s *Service) GoogleStart(ctx context.Context, locale string) (in.GoogleStartResult, error) {
	if s.google == nil {
		return in.GoogleStartResult{}, ErrGoogleOff
	}
	if locale != "vi" && locale != "en" {
		locale = "vi"
	}
	state, err := randomToken()
	if err != nil {
		return in.GoogleStartResult{}, err
	}
	nonce, err := randomToken()
	if err != nil {
		return in.GoogleStartResult{}, err
	}
	verifier, err := randomToken() // 43 URL-safe characters, as RFC 7636 asks (43-128)
	if err != nil {
		return in.GoogleStartResult{}, err
	}
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	if err := s.google.States.Save(ctx, hashToken(state), out.GoogleFlow{Verifier: verifier, Nonce: nonce, Locale: locale}, googleStateTTL); err != nil {
		return in.GoogleStartResult{}, fmt.Errorf("save google state: %w", err)
	}
	return in.GoogleStartResult{AuthURL: s.google.Client.AuthURL(state, nonce, challenge), State: state}, nil
}

// GoogleCallback finishes the sign-in. The caller has already matched the state with its cookie.
// The state is used up first, whatever happens next, so a replayed callback always fails.
func (s *Service) GoogleCallback(ctx context.Context, req in.GoogleCallbackInput) (in.GoogleCallbackResult, error) {
	var res in.GoogleCallbackResult
	if s.google == nil {
		return res, ErrGoogleOff
	}
	if req.State == "" {
		return res, ErrGoogleState
	}
	flow, err := s.google.States.Take(ctx, hashToken(req.State))
	if errors.Is(err, out.ErrGoogleStateNotFound) {
		return res, ErrGoogleState
	}
	if err != nil {
		return res, fmt.Errorf("take google state: %w", err)
	}
	res.Locale = flow.Locale
	if req.ProviderError != "" {
		if req.ProviderError == "access_denied" {
			return res, ErrGoogleDenied
		}
		return res, ErrGoogleExchange
	}
	if req.Code == "" {
		return res, ErrGoogleExchange
	}
	claims, err := s.google.Client.Exchange(ctx, req.Code, flow.Verifier)
	if err != nil {
		return res, ErrGoogleExchange
	}
	if err := s.checkGoogleClaims(claims, flow.Nonce); err != nil {
		return res, err
	}
	u, err := s.googleUser(ctx, claims)
	if err != nil {
		return res, err
	}
	res.Tokens, err = s.openSession(ctx, u)
	return res, err
}

// checkGoogleClaims applies OpenID Connect Core 3.1.3.7. The signature is not checked: the token came
// straight from Google's token endpoint over TLS (item 6 allows that).
func (s *Service) checkGoogleClaims(c out.GoogleClaims, nonce string) error {
	switch {
	case c.Issuer != "accounts.google.com" && c.Issuer != "https://accounts.google.com":
		return fmt.Errorf("%w: iss", ErrGoogleClaims)
	case c.Audience == "" || subtle.ConstantTimeCompare([]byte(c.Audience), []byte(s.google.ClientID)) != 1:
		return fmt.Errorf("%w: aud", ErrGoogleClaims)
	case !s.now().Before(c.ExpiresAt):
		return fmt.Errorf("%w: exp", ErrGoogleClaims)
	case nonce == "" || subtle.ConstantTimeCompare([]byte(c.Nonce), []byte(nonce)) != 1:
		return fmt.Errorf("%w: nonce", ErrGoogleClaims)
	case c.Subject == "" || c.Email == "":
		return fmt.Errorf("%w: sub or email", ErrGoogleClaims)
	case !c.EmailVerified:
		return ErrGoogleEmailUnverified
	}
	return nil
}

// googleUser finds or makes the account for a checked id_token (rules in docs/BE_ARCHITECTURE.md).
func (s *Service) googleUser(ctx context.Context, c out.GoogleClaims) (user.User, error) {
	email := user.NormalizeEmail(c.Email)
	if err := user.ValidateEmail(email); err != nil {
		return user.User{}, fmt.Errorf("%w: email", ErrGoogleClaims)
	}
	// Two tries: a sign-up that races ours makes Create fail, and the second pass then finds it.
	for range 2 {
		u, err := s.users.FindByGoogleSub(ctx, c.Subject)
		if err == nil {
			return u, nil
		}
		if !errors.Is(err, user.ErrNotFound) {
			return user.User{}, fmt.Errorf("find user by google sub: %w", err)
		}
		u, err = s.users.FindByEmail(ctx, email)
		if err == nil {
			if u.GoogleSub != "" {
				return user.User{}, ErrGoogleAccountConflict
			}
			// Unverified email: the repository also drops the password and revokes sessions.
			linked, err := s.users.LinkGoogle(ctx, u.ID, c.Subject, s.now().UTC().Truncate(time.Microsecond))
			if errors.Is(err, user.ErrNotFound) || errors.Is(err, user.ErrEmailTaken) {
				return user.User{}, ErrGoogleAccountConflict
			}
			return linked, err
		}
		if !errors.Is(err, user.ErrNotFound) {
			return user.User{}, fmt.Errorf("find user by email: %w", err)
		}
		if !s.google.RegistrationEnabled {
			return user.User{}, ErrGoogleRegistrationClosed
		}
		created, err := s.users.Create(ctx, user.User{Email: email, FullName: googleName(c.Name, email), Role: user.RoleUser,
			GoogleSub: c.Subject, EmailVerifiedAt: s.now().UTC().Truncate(time.Microsecond)})
		if errors.Is(err, user.ErrEmailTaken) {
			continue
		}
		return created, err
	}
	return user.User{}, ErrGoogleAccountConflict
}

// googleName takes the Google name, else the part of the email before @, cut to the length limit.
func googleName(name, email string) string {
	if n, err := user.NormalizeName(name); err == nil {
		return n
	}
	local, _, _ := strings.Cut(email, "@")
	if utf8.RuneCountInString(local) > user.MaxNameChars {
		local = string([]rune(local)[:user.MaxNameChars])
	}
	return local
}
