package postgres

import (
	"context"
	"io/fs"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"stock-analysis/backend/db"
	user "stock-analysis/backend/internal/auth/domain"
	platformpg "stock-analysis/backend/internal/platform/postgres"
)

// Runs against a real PostgreSQL: set TEST_DATABASE_URL (the database gets the migrations).
func TestUserRepositoryIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	migrations, err := fs.Sub(db.Migrations, "migrations")
	require.NoError(t, err)
	require.NoError(t, platformpg.Migrate(migrations, url))
	pool, err := pgxpool.New(ctx, url)
	require.NoError(t, err)
	defer pool.Close()
	repo := NewUserRepository(pool)

	email := "repo" + time.Now().Format("150405.000000") + "@t.test"
	u, err := repo.Create(ctx, user.User{Email: email, PasswordHash: "h1", FullName: "A", Role: user.RoleUser})
	require.NoError(t, err)
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, u.ID) })
	assert.True(t, u.PasswordChangedAt.IsZero(), "never changed yet")

	// Email is unique, also in another case.
	_, err = repo.Create(ctx, user.User{Email: "  " + upper(email), PasswordHash: "h", Role: user.RoleUser})
	assert.ErrorIs(t, err, user.ErrEmailTaken)

	// The moment is stored at microsecond precision, exactly as the service truncates it.
	changed := time.Now().UTC().Truncate(time.Microsecond)
	require.NoError(t, repo.UpdatePassword(ctx, u.ID, "h2", changed))
	got, err := repo.FindByID(ctx, u.ID)
	require.NoError(t, err)
	assert.Equal(t, "h2", got.PasswordHash)
	assert.True(t, got.PasswordChangedAt.Equal(changed), "%v != %v", got.PasswordChangedAt, changed)
	byEmail, err := repo.FindByEmail(ctx, email)
	require.NoError(t, err)
	assert.True(t, byEmail.PasswordChangedAt.Equal(changed))

	named, err := repo.UpdateFullName(ctx, u.ID, "B")
	require.NoError(t, err)
	assert.Equal(t, "B", named.FullName)

	assert.ErrorIs(t, repo.UpdatePassword(ctx, "00000000-0000-0000-0000-000000000000", "h", changed), user.ErrNotFound)
	_, err = repo.UpdateFullName(ctx, "00000000-0000-0000-0000-000000000000", "x")
	assert.ErrorIs(t, err, user.ErrNotFound)
}

func upper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - 32
		}
	}
	return string(b)
}
