package application

import (
	"context"
	"errors"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"crypto/sha256"
	"encoding/base64"
	user "stock-analysis/backend/internal/auth/domain"
	"stock-analysis/backend/internal/auth/port/in"
	"stock-analysis/backend/internal/auth/port/out"
)

const testClientID = "client-123"

type googleEnv struct {
	testEnv
	g      *fakeGoogle
	states *memGoogleStates
}

func newGoogleEnv(t *testing.T, registration bool) googleEnv {
	t.Helper()
	env := newTestEnv(t)
	ge := googleEnv{testEnv: env, g: &fakeGoogle{}, states: &memGoogleStates{m: map[string]out.GoogleFlow{}}}
	env.svc.WithGoogle(GoogleDeps{Client: ge.g, States: ge.states, ClientID: testClientID, RegistrationEnabled: registration})
	return ge
}

// run does start + callback; mod edits the claims Google "returns" (nonce is filled in from the flow).
func (e googleEnv) run(t *testing.T, claims out.GoogleClaims, mod func(*out.GoogleClaims)) (in.GoogleCallbackResult, error) {
	t.Helper()
	ctx := context.Background()
	st, err := e.svc.GoogleStart(ctx, "en")
	require.NoError(t, err)
	u, err := url.Parse(st.AuthURL)
	require.NoError(t, err)
	claims.Nonce = u.Query().Get("nonce")
	if claims.Issuer == "" {
		claims.Issuer = "https://accounts.google.com"
	}
	if claims.Audience == "" {
		claims.Audience = testClientID
	}
	if claims.ExpiresAt.IsZero() {
		claims.ExpiresAt = e.clk.Now().Add(time.Hour)
	}
	if mod != nil {
		mod(&claims)
	}
	e.g.claims = claims
	return e.svc.GoogleCallback(ctx, in.GoogleCallbackInput{State: st.State, Code: "code"})
}

func goodClaims() out.GoogleClaims {
	return out.GoogleClaims{Subject: "sub-1", Email: "New.Person@Gmail.com", EmailVerified: true, Name: "New Person"}
}

func TestGoogleStartKeepsFlowAndPKCE(t *testing.T) {
	e := newGoogleEnv(t, true)
	st, err := e.svc.GoogleStart(context.Background(), "xx")
	require.NoError(t, err)
	flow, err := e.states.Take(context.Background(), hashToken(st.State))
	require.NoError(t, err)
	assert.Equal(t, "vi", flow.Locale, "unknown locale falls back")
	assert.NotEmpty(t, flow.Verifier)
	assert.Contains(t, st.AuthURL, "nonce="+flow.Nonce)
	assert.Contains(t, st.AuthURL, "cc="+challengeOf(flow.Verifier))
}

func TestGoogleNewUser(t *testing.T) {
	e := newGoogleEnv(t, true)
	res, err := e.run(t, goodClaims(), nil)
	require.NoError(t, err)
	assert.Equal(t, "en", res.Locale)
	u := res.Tokens.User
	assert.Equal(t, "new.person@gmail.com", u.Email)
	assert.Equal(t, "New Person", u.FullName)
	assert.Equal(t, user.RoleUser, u.Role)
	assert.False(t, u.HasPassword())
	assert.False(t, u.EmailVerifiedAt.IsZero())
	assert.NotEmpty(t, res.Tokens.RefreshToken)
	assert.NotEmpty(t, e.g.gotVer, "the PKCE verifier is sent to Google")

	_, err = e.svc.Login(context.Background(), "new.person@gmail.com", "")
	assert.ErrorIs(t, err, user.ErrInvalidCredentials, "no password matches, not even an empty one")
	_, err = e.svc.ChangePassword(context.Background(), u.ID, "x", "longenough")
	assert.ErrorIs(t, err, user.ErrValidation)
}

func TestGoogleNameFallback(t *testing.T) {
	e := newGoogleEnv(t, true)
	res, err := e.run(t, goodClaims(), func(c *out.GoogleClaims) { c.Name = "   " })
	require.NoError(t, err)
	assert.Equal(t, "new.person", res.Tokens.User.FullName)
}

func TestGoogleExistingSub(t *testing.T) {
	e := newGoogleEnv(t, true)
	first, err := e.run(t, goodClaims(), nil)
	require.NoError(t, err)
	// Same sub, even with registration closed and another email: still the same account.
	e.svc.google.RegistrationEnabled = false
	again, err := e.run(t, goodClaims(), func(c *out.GoogleClaims) { c.Email = "renamed@gmail.com" })
	require.NoError(t, err)
	assert.Equal(t, first.Tokens.User.ID, again.Tokens.User.ID)
}

func TestGoogleLinkVerifiedKeepsPassword(t *testing.T) {
	e := newGoogleEnv(t, true)
	// The seeded admin is verified: linking keeps the password and the sessions.
	old, err := e.svc.Login(context.Background(), "admin@example.com", "correct-horse")
	require.NoError(t, err)
	res, err := e.run(t, goodClaims(), func(c *out.GoogleClaims) { c.Email = "admin@example.com" })
	require.NoError(t, err)
	assert.Equal(t, "u-admin@example.com", res.Tokens.User.ID)
	assert.True(t, res.Tokens.User.HasPassword())
	_, err = e.svc.Login(context.Background(), "admin@example.com", "correct-horse")
	assert.NoError(t, err)
	_, err = e.svc.Refresh(context.Background(), old.RefreshToken)
	assert.NoError(t, err, "older sessions survive")
}

func TestGoogleLinkUnverifiedClearsPasswordAndSessions(t *testing.T) {
	e := newGoogleEnv(t, true)
	ctx := context.Background()
	// Someone registered a stranger's address in advance.
	squat, err := e.svc.Register(ctx, "victim@gmail.com", "attacker-pass", "Squatter")
	require.NoError(t, err)
	e.clk.Advance(time.Minute)

	res, err := e.run(t, goodClaims(), func(c *out.GoogleClaims) { c.Email = "victim@gmail.com" })
	require.NoError(t, err)
	assert.False(t, res.Tokens.User.HasPassword())
	assert.False(t, res.Tokens.User.EmailVerifiedAt.IsZero())

	_, err = e.svc.Login(ctx, "victim@gmail.com", "attacker-pass")
	assert.ErrorIs(t, err, user.ErrInvalidCredentials)
	_, err = e.svc.Refresh(ctx, squat.RefreshToken)
	assert.ErrorIs(t, err, ErrInvalidRefreshToken, "the squatter's session is revoked")
	_, err = e.svc.Refresh(ctx, res.Tokens.RefreshToken)
	assert.NoError(t, err, "the real owner's new session works")
}

func TestGoogleSecondAccountForLinkedEmailRefused(t *testing.T) {
	e := newGoogleEnv(t, true)
	_, err := e.run(t, goodClaims(), nil)
	require.NoError(t, err)
	_, err = e.run(t, goodClaims(), func(c *out.GoogleClaims) { c.Subject = "sub-2" })
	assert.ErrorIs(t, err, ErrGoogleAccountConflict)
}

func TestGoogleRegistrationClosed(t *testing.T) {
	e := newGoogleEnv(t, false)
	res, err := e.run(t, goodClaims(), nil)
	assert.ErrorIs(t, err, ErrGoogleRegistrationClosed)
	assert.Equal(t, "en", res.Locale)
	// Linking an existing account is still allowed.
	_, err = e.run(t, goodClaims(), func(c *out.GoogleClaims) { c.Email = "admin@example.com" })
	assert.NoError(t, err)
}

func TestGoogleStateIsSingleUseAndChecked(t *testing.T) {
	e := newGoogleEnv(t, true)
	ctx := context.Background()
	st, err := e.svc.GoogleStart(ctx, "vi")
	require.NoError(t, err)
	e.g.claims = goodClaims()

	_, err = e.svc.GoogleCallback(ctx, in.GoogleCallbackInput{State: "forged", Code: "c"})
	assert.ErrorIs(t, err, ErrGoogleState)
	_, err = e.svc.GoogleCallback(ctx, in.GoogleCallbackInput{State: "", Code: "c"})
	assert.ErrorIs(t, err, ErrGoogleState)

	// The first use fails on the claims (nonce is empty) but still burns the state.
	_, err = e.svc.GoogleCallback(ctx, in.GoogleCallbackInput{State: st.State, Code: "c"})
	assert.ErrorIs(t, err, ErrGoogleClaims)
	_, err = e.svc.GoogleCallback(ctx, in.GoogleCallbackInput{State: st.State, Code: "c"})
	assert.ErrorIs(t, err, ErrGoogleState, "replay")
}

func TestGoogleDeniedAndProviderError(t *testing.T) {
	e := newGoogleEnv(t, true)
	ctx := context.Background()
	st, _ := e.svc.GoogleStart(ctx, "en")
	res, err := e.svc.GoogleCallback(ctx, in.GoogleCallbackInput{State: st.State, ProviderError: "access_denied"})
	assert.ErrorIs(t, err, ErrGoogleDenied)
	assert.Equal(t, "en", res.Locale)
	st, _ = e.svc.GoogleStart(ctx, "en")
	_, err = e.svc.GoogleCallback(ctx, in.GoogleCallbackInput{State: st.State, ProviderError: "server_error"})
	assert.ErrorIs(t, err, ErrGoogleExchange)
	st, _ = e.svc.GoogleStart(ctx, "en")
	_, err = e.svc.GoogleCallback(ctx, in.GoogleCallbackInput{State: st.State}) // no code
	assert.ErrorIs(t, err, ErrGoogleExchange)
}

func TestGoogleExchangeFailure(t *testing.T) {
	e := newGoogleEnv(t, true)
	e.g.err = errors.New("boom")
	ctx := context.Background()
	st, _ := e.svc.GoogleStart(ctx, "vi")
	_, err := e.svc.GoogleCallback(ctx, in.GoogleCallbackInput{State: st.State, Code: "c"})
	assert.ErrorIs(t, err, ErrGoogleExchange)
}

func TestGoogleClaimChecks(t *testing.T) {
	e := newGoogleEnv(t, true)
	for name, tc := range map[string]struct {
		mod  func(*out.GoogleClaims)
		want error
	}{
		"bad issuer":     {func(c *out.GoogleClaims) { c.Issuer = "https://evil.test" }, ErrGoogleClaims},
		"bare issuer ok": {func(c *out.GoogleClaims) { c.Issuer = "accounts.google.com" }, nil},
		"wrong audience": {func(c *out.GoogleClaims) { c.Audience = "other-client" }, ErrGoogleClaims},
		"expired":        {func(c *out.GoogleClaims) { c.ExpiresAt = e.clk.Now().Add(-time.Second) }, ErrGoogleClaims},
		"wrong nonce":    {func(c *out.GoogleClaims) { c.Nonce = "not-mine" }, ErrGoogleClaims},
		"empty nonce":    {func(c *out.GoogleClaims) { c.Nonce = "" }, ErrGoogleClaims},
		"no sub":         {func(c *out.GoogleClaims) { c.Subject = "" }, ErrGoogleClaims},
		"no email":       {func(c *out.GoogleClaims) { c.Email = "" }, ErrGoogleClaims},
		"unverified":     {func(c *out.GoogleClaims) { c.EmailVerified = false }, ErrGoogleEmailUnverified},
	} {
		c := goodClaims()
		c.Subject = "sub-" + name
		c.Email = name[:2] + "x" + "@gmail.com"
		_, err := e.run(t, c, tc.mod)
		if tc.want == nil {
			assert.NoError(t, err, name)
		} else {
			assert.ErrorIs(t, err, tc.want, name)
		}
	}
}

func TestGoogleOff(t *testing.T) {
	env := newTestEnv(t)
	_, err := env.svc.GoogleStart(context.Background(), "vi")
	assert.ErrorIs(t, err, ErrGoogleOff)
	_, err = env.svc.GoogleCallback(context.Background(), in.GoogleCallbackInput{State: "s"})
	assert.ErrorIs(t, err, ErrGoogleOff)
}

func TestResetOnGoogleAccountSetsFirstPasswordAndVerifies(t *testing.T) {
	e := newGoogleEnv(t, true)
	ctx := context.Background()
	res, err := e.run(t, goodClaims(), nil)
	require.NoError(t, err)
	require.NoError(t, e.svc.RequestReset(ctx, "new.person@gmail.com", "en"))
	require.Len(t, e.mailer.sent, 1)
	token := resetToken(t, e.mailer.sent[0])
	require.NoError(t, e.svc.ResetPassword(ctx, token, "first-password"))
	got, err := e.svc.Me(ctx, res.Tokens.User.ID)
	require.NoError(t, err)
	assert.True(t, got.HasPassword())
	_, err = e.svc.Login(ctx, "new.person@gmail.com", "first-password")
	assert.NoError(t, err)
}

func TestResetVerifiesEmail(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	reg, err := env.svc.Register(ctx, "plain@example.com", "longenough", "Plain")
	require.NoError(t, err)
	assert.True(t, reg.User.EmailVerifiedAt.IsZero())
	require.NoError(t, env.svc.RequestReset(ctx, "plain@example.com", "en"))
	require.NoError(t, env.svc.ResetPassword(ctx, resetToken(t, env.mailer.sent[0]), "another-pass"))
	got, _ := env.svc.Me(ctx, reg.User.ID)
	assert.False(t, got.EmailVerifiedAt.IsZero())
}

func TestEnsureAdminIsVerified(t *testing.T) {
	env := newTestEnv(t)
	u, err := env.svc.users.FindByEmail(context.Background(), "admin@example.com")
	require.NoError(t, err)
	assert.False(t, u.EmailVerifiedAt.IsZero())
}

func challengeOf(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
