package application

import (
	"context"
	"errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	user "stock-analysis/backend/internal/auth/domain"
	"testing"
	"time"
)

func TestLogin(t *testing.T) {
	svc, sessions := newTestService(t)
	ctx := context.Background()

	tokens, err := svc.Login(ctx, "  ADMIN@example.com ", "correct-horse")
	require.NoError(t, err)
	assert.NotEmpty(t, tokens.AccessToken)
	assert.NotEmpty(t, tokens.RefreshToken)
	assert.Equal(t, user.RoleAdmin, tokens.User.Role)
	assert.Len(t, sessions.m, 1)
	_, stored := sessions.m[tokens.RefreshToken]
	assert.False(t, stored, "raw refresh token must not be stored")

	id, err := svc.VerifyAccessToken(tokens.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, tokens.User.ID, id.UserID)

	_, err = svc.Login(ctx, "admin@example.com", "wrong")
	assert.ErrorIs(t, err, user.ErrInvalidCredentials)
	_, err = svc.Login(ctx, "nobody@example.com", "correct-horse")
	assert.ErrorIs(t, err, user.ErrInvalidCredentials)
}

func TestRefreshRotatesWithShortGrace(t *testing.T) {
	env := newTestEnv(t)
	svc, ctx := env.svc, context.Background()
	first, err := svc.Login(ctx, "admin@example.com", "correct-horse")
	require.NoError(t, err)

	second, err := svc.Refresh(ctx, first.RefreshToken)
	require.NoError(t, err)
	assert.NotEqual(t, first.RefreshToken, second.RefreshToken)

	// A reload or second tab still holding the old cookie inside the grace window is not signed out.
	env.clk.Advance(10 * time.Second)
	_, err = svc.Refresh(ctx, first.RefreshToken)
	assert.NoError(t, err)

	// The window started at the first use and was not renewed by the second.
	env.clk.Advance(21 * time.Second)
	_, err = svc.Refresh(ctx, first.RefreshToken)
	assert.ErrorIs(t, err, ErrInvalidRefreshToken, "old refresh token must stop working after the grace")

	_, err = svc.Refresh(ctx, "")
	assert.ErrorIs(t, err, ErrInvalidRefreshToken)
}

func TestLogoutRevokesSession(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()
	tokens, err := svc.Login(ctx, "admin@example.com", "correct-horse")
	require.NoError(t, err)

	require.NoError(t, svc.Logout(ctx, tokens.RefreshToken))
	_, err = svc.Refresh(ctx, tokens.RefreshToken)
	assert.True(t, errors.Is(err, ErrInvalidRefreshToken))
}

func TestVerifyRejectsTamperedToken(t *testing.T) {
	svc, _ := newTestService(t)
	tokens, err := svc.Login(context.Background(), "admin@example.com", "correct-horse")
	require.NoError(t, err)
	_, err = svc.VerifyAccessToken(tokens.AccessToken + "x")
	assert.ErrorIs(t, err, ErrInvalidAccessToken)
}
