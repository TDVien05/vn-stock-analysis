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
	market "stock-analysis/backend/internal/market/domain"
	platformpg "stock-analysis/backend/internal/platform/postgres"
)

// Runs against a real PostgreSQL: set TEST_DATABASE_URL (the database gets the migrations).
func TestCompanyRepositoryReplaceAndRead(t *testing.T) {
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
	var admin string
	require.NoError(t, pool.QueryRow(ctx, `INSERT INTO users (email, password_hash) VALUES ($1, 'x') RETURNING id`,
		"company-"+time.Now().Format("150405.000000")+"@t.test").Scan(&admin))
	_, _ = pool.Exec(ctx, `DELETE FROM company_profiles WHERE symbol LIKE 'ZZT%'`)
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM company_profiles WHERE symbol LIKE 'ZZT%'`) })

	repo := NewCompanyRepository(pool)
	sector, shares := "Sector A", int64(1500)
	at := time.Date(2026, 12, 21, 3, 0, 0, 0, time.UTC)
	full := market.Company{Symbol: "ZZT1", Sector: &sector, SharesOutstanding: &shares,
		Leaders: []market.Leader{{Name: "N", Position: "P"}}, Shareholders: []market.Shareholder{{Name: "H", Percent: 12.5}}}
	require.NoError(t, repo.ReplaceMany(ctx, []market.Company{full, {Symbol: "ZZT2", Sector: &sector}}, admin, at))

	got, err := repo.Get(ctx, "ZZT1")
	require.NoError(t, err)
	assert.Equal(t, full.Leaders, got.Leaders)
	assert.Equal(t, full.Shareholders, got.Shareholders)
	assert.Equal(t, shares, *got.SharesOutstanding)
	assert.True(t, got.ImportedAt.Equal(at))
	var by *string
	require.NoError(t, pool.QueryRow(ctx, `SELECT imported_by::text FROM company_profiles WHERE symbol='ZZT1'`).Scan(&by))
	assert.Equal(t, admin, *by)

	// Replacing clears what the new row leaves empty.
	require.NoError(t, repo.ReplaceMany(ctx, []market.Company{{Symbol: "ZZT1", Sector: &sector}}, admin, at))
	got, _ = repo.Get(ctx, "ZZT1")
	assert.Nil(t, got.SharesOutstanding)
	assert.Empty(t, got.Leaders)
	assert.NotNil(t, got.Leaders)

	// One bad row (shares must be > 0) rolls the whole batch back.
	zero := int64(0)
	err = repo.ReplaceMany(ctx, []market.Company{{Symbol: "ZZT3", Sector: &sector}, {Symbol: "ZZT4", SharesOutstanding: &zero}}, admin, at)
	require.Error(t, err)
	_, err = repo.Get(ctx, "ZZT3")
	assert.ErrorIs(t, err, market.ErrNoData)

	sums, err := repo.Summaries(ctx)
	require.NoError(t, err)
	assert.Equal(t, sector, *sums["ZZT2"].Sector)
}
