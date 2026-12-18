package application

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	user "stock-analysis/backend/internal/auth/domain"
)

func TestRegister(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	tok, err := env.svc.Register(ctx, "  New.User@Example.com ", "longenough", "  Nguyễn Văn A ")
	require.NoError(t, err)
	assert.Equal(t, "new.user@example.com", tok.User.Email)
	assert.Equal(t, "Nguyễn Văn A", tok.User.FullName)
	assert.Equal(t, user.RoleUser, tok.User.Role, "role is never taken from the caller")
	assert.NotEmpty(t, tok.RefreshToken)
	_, err = env.svc.Login(ctx, "new.user@example.com", "longenough")
	assert.NoError(t, err)

	_, err = env.svc.Register(ctx, "NEW.user@example.com", "longenough", "Other")
	assert.ErrorIs(t, err, user.ErrEmailTaken)
	_, err = env.svc.Register(ctx, "admin@example.com", "longenough", "Other")
	assert.ErrorIs(t, err, user.ErrEmailTaken)
}

func TestRegisterValidation(t *testing.T) {
	env := newTestEnv(t)
	for name, c := range map[string]struct{ email, password, name string }{
		"no domain":     {"a@", "longenough", "A"},
		"display name":  {"Bob <bob@example.com>", "longenough", "A"},
		"angle only":    {"<bob@example.com>", "longenough", "A"},
		"two addresses": {"a@b.co, c@d.co", "longenough", "A"},
		"too long":      {strings.Repeat("a", 250) + "@b.co", "longenough", "A"},
		"short pw":      {"a@b.co", "short", "A"},
		"blank pw":      {"a@b.co", "         ", "A"},
		"long pw":       {"a@b.co", strings.Repeat("x", 73), "A"},
		"blank name":    {"a@b.co", "longenough", "   "},
		"long name":     {"a@b.co", "longenough", strings.Repeat("n", 81)},
		"control name":  {"a@b.co", "longenough", "A\nB"},
	} {
		_, err := env.svc.Register(context.Background(), c.email, c.password, c.name)
		assert.ErrorIs(t, err, user.ErrValidation, name)
	}
	// Boundaries that are fine: 8 multi-byte characters, exactly 72 bytes, an 80 character name.
	_, err := env.svc.Register(context.Background(), "ok1@b.co", "ââââââââ", strings.Repeat("n", 80))
	assert.NoError(t, err)
	_, err = env.svc.Register(context.Background(), "ok2@b.co", strings.Repeat("x", 72), "A")
	assert.NoError(t, err)
}

func TestUpdateProfile(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	tok, err := env.svc.Login(ctx, "admin@example.com", "correct-horse")
	require.NoError(t, err)
	u, err := env.svc.UpdateProfile(ctx, tok.User.ID, "  New Name ")
	require.NoError(t, err)
	assert.Equal(t, "New Name", u.FullName)
	_, err = env.svc.UpdateProfile(ctx, tok.User.ID, " ")
	assert.ErrorIs(t, err, user.ErrValidation)
}

func TestChangePasswordRevokesOtherSessions(t *testing.T) {
	env := newTestEnv(t)
	svc, ctx := env.svc, context.Background()
	phone, err := svc.Login(ctx, "admin@example.com", "correct-horse")
	require.NoError(t, err)
	laptop, err := svc.Login(ctx, "admin@example.com", "correct-horse")
	require.NoError(t, err)
	env.clk.Advance(time.Minute)

	_, err = svc.ChangePassword(ctx, phone.User.ID, "wrong-one", "brand-new-pass")
	assert.ErrorIs(t, err, user.ErrInvalidCredentials)
	_, err = svc.ChangePassword(ctx, phone.User.ID, "correct-horse", "correct-horse")
	assert.ErrorIs(t, err, user.ErrValidation, "same password")
	_, err = svc.ChangePassword(ctx, phone.User.ID, "correct-horse", "short")
	assert.ErrorIs(t, err, user.ErrValidation)

	fresh, err := svc.ChangePassword(ctx, phone.User.ID, "correct-horse", "brand-new-pass")
	require.NoError(t, err)

	_, err = svc.Login(ctx, "admin@example.com", "correct-horse")
	assert.ErrorIs(t, err, user.ErrInvalidCredentials, "old password no longer works")
	_, err = svc.Login(ctx, "admin@example.com", "brand-new-pass")
	assert.NoError(t, err)

	_, err = svc.Refresh(ctx, laptop.RefreshToken)
	assert.ErrorIs(t, err, ErrInvalidRefreshToken, "other device is signed out")
	_, err = svc.Refresh(ctx, phone.RefreshToken)
	assert.ErrorIs(t, err, ErrInvalidRefreshToken, "so is the old session of this device")
	// The session opened by the change itself still works, even in the same instant (no clock tick).
	_, err = svc.Refresh(ctx, fresh.RefreshToken)
	assert.NoError(t, err)
}

func TestSessionWithoutIssuedAtUsesExpiry(t *testing.T) {
	env := newTestEnv(t)
	svc, ctx := env.svc, context.Background()
	old, err := svc.Login(ctx, "admin@example.com", "correct-horse")
	require.NoError(t, err)
	h := hashToken(old.RefreshToken)
	sess := env.sessions.m[h]
	sess.IssuedAt = time.Time{} // as stored before the field existed
	env.sessions.m[h] = sess
	env.clk.Advance(time.Minute)
	_, err = svc.ChangePassword(ctx, old.User.ID, "correct-horse", "brand-new-pass")
	require.NoError(t, err)
	_, err = svc.Refresh(ctx, old.RefreshToken)
	assert.ErrorIs(t, err, ErrInvalidRefreshToken)
}

// resetToken pulls the token out of the one mail sent.
func resetToken(t *testing.T, m sentMail) string {
	t.Helper()
	i := strings.Index(m.Body, "https://")
	require.GreaterOrEqual(t, i, 0)
	link := strings.Fields(m.Body[i:])[0]
	u, err := url.Parse(link)
	require.NoError(t, err)
	assert.Empty(t, u.RawQuery, "the token must not be in the query")
	frag, err := url.ParseQuery(u.Fragment)
	require.NoError(t, err)
	return frag.Get("token")
}

func TestForgotAndResetPassword(t *testing.T) {
	env := newTestEnv(t)
	svc, ctx := env.svc, context.Background()
	other, err := svc.Login(ctx, "admin@example.com", "correct-horse")
	require.NoError(t, err)
	env.clk.Advance(time.Minute)

	require.NoError(t, svc.RequestReset(ctx, " Admin@Example.com ", "vi"))
	require.Len(t, env.mailer.sent, 1)
	m := env.mailer.sent[0]
	assert.Equal(t, "admin@example.com", m.To)
	assert.Contains(t, m.Body, "https://app.test/vi/reset-password#token=")
	token := resetToken(t, m)
	assert.Len(t, token, 43)
	for h := range env.resets.m {
		assert.NotContains(t, h, token, "only a hash is stored")
	}

	// A weak password is refused before the token is consumed.
	err = svc.ResetPassword(ctx, token, "short")
	assert.ErrorIs(t, err, user.ErrValidation)
	require.NoError(t, svc.ResetPassword(ctx, token, "brand-new-pass"))
	// Single use.
	assert.ErrorIs(t, svc.ResetPassword(ctx, token, "another-pass-1"), ErrInvalidResetToken)
	assert.ErrorIs(t, svc.ResetPassword(ctx, "nope", "another-pass-1"), ErrInvalidResetToken)
	assert.ErrorIs(t, svc.ResetPassword(ctx, "", "another-pass-1"), ErrInvalidResetToken)

	_, err = svc.Login(ctx, "admin@example.com", "brand-new-pass")
	assert.NoError(t, err)
	_, err = svc.Refresh(ctx, other.RefreshToken)
	assert.ErrorIs(t, err, ErrInvalidRefreshToken, "reset signs out every session")
}

func TestPasswordChangeKillsOlderResetLinks(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	require.NoError(t, env.svc.RequestReset(ctx, "admin@example.com", "en"))
	require.NoError(t, env.svc.RequestReset(ctx, "admin@example.com", "en"))
	older, newer := resetToken(t, env.mailer.sent[0]), resetToken(t, env.mailer.sent[1])
	require.NoError(t, env.svc.ResetPassword(ctx, newer, "brand-new-pass"))
	assert.ErrorIs(t, env.svc.ResetPassword(ctx, older, "another-pass-1"), ErrInvalidResetToken)
}

func TestForgotPasswordHidesAccounts(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	assert.NoError(t, env.svc.RequestReset(ctx, "nobody@example.com", "en"))
	assert.Empty(t, env.mailer.sent)
	assert.Empty(t, env.resets.m)
	assert.NoError(t, env.svc.RequestReset(ctx, "admin@example.com", "en"))
	assert.Len(t, env.mailer.sent, 1)
	assert.Contains(t, env.mailer.sent[0].Body, "https://app.test/en/reset-password#token=")

	assert.ErrorIs(t, env.svc.RequestReset(ctx, "admin@example.com", "fr"), user.ErrValidation)
	assert.ErrorIs(t, env.svc.RequestReset(ctx, "not-an-email", "en"), user.ErrValidation)
}

func TestForgotPasswordLimitsMailsPerEmail(t *testing.T) {
	env := newTestEnv(t)
	for range 6 {
		require.NoError(t, env.svc.RequestReset(context.Background(), "admin@example.com", "en"))
	}
	assert.Len(t, env.mailer.sent, 3, "at most 3 mails per email per hour, and the reply never changes")
}

func TestPasswordResetNeedsMailer(t *testing.T) {
	env := newTestEnv(t)
	env.mailer.on = false
	assert.False(t, env.svc.PasswordResetEnabled())
	assert.ErrorIs(t, env.svc.RequestReset(context.Background(), "admin@example.com", "en"), ErrEmailNotConfigured)
	assert.ErrorIs(t, env.svc.ResetPassword(context.Background(), "t", "longenough"), ErrEmailNotConfigured)
}

func TestResetJobSurvivesPanic(t *testing.T) {
	env := newTestEnv(t)
	env.svc.reset.Limiter = panicLimiter{}
	done := make(chan struct{})
	env.svc.spawn = func(f func()) { go func() { defer close(done); f() }() }
	require.NoError(t, env.svc.RequestReset(context.Background(), "admin@example.com", "en"))
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("job did not finish")
	}
}

type panicLimiter struct{}

func (panicLimiter) Allow(context.Context, string, int, time.Duration) (bool, error) {
	panic(errors.New("boom"))
}
