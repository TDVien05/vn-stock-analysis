// Package postgres stores the imported company profiles on PostgreSQL via sqlc + pgx.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"stock-analysis/backend/internal/market/adapter/out/postgres/sqlc"
	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

// CompanyRepository implements out.CompanyStore.
type CompanyRepository struct{ pool *pgxpool.Pool }

var _ out.CompanyStore = (*CompanyRepository)(nil)

// NewCompanyRepository returns a store backed by the pool.
func NewCompanyRepository(pool *pgxpool.Pool) *CompanyRepository {
	return &CompanyRepository{pool: pool}
}

// ReplaceMany upserts every company in one transaction: a failure leaves all of them as they were.
func (r *CompanyRepository) ReplaceMany(ctx context.Context, cs []market.Company, importedBy string, at time.Time) error {
	var by *string
	if importedBy != "" {
		by = &importedBy
	}
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlc.New(tx)
		for _, c := range cs {
			leaders, err := json.Marshal(nonNil(c.Leaders))
			if err != nil {
				return err
			}
			holders, err := json.Marshal(nonNil(c.Shareholders))
			if err != nil {
				return err
			}
			err = q.UpsertCompany(ctx, sqlc.UpsertCompanyParams{Symbol: c.Symbol, Sector: c.Sector,
				SharesOutstanding: c.SharesOutstanding, Leaders: leaders, Shareholders: holders, ImportedBy: by, ImportedAt: at})
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// Get returns one profile or market.ErrNoData.
func (r *CompanyRepository) Get(ctx context.Context, symbol string) (market.Company, error) {
	row, err := sqlc.New(r.pool).GetCompany(ctx, symbol)
	if errors.Is(err, pgx.ErrNoRows) {
		return market.Company{}, market.ErrNoData
	}
	if err != nil {
		return market.Company{}, err
	}
	c := market.Company{Symbol: row.Symbol, Sector: row.Sector, SharesOutstanding: row.SharesOutstanding, ImportedAt: row.ImportedAt}
	if err := json.Unmarshal(row.Leaders, &c.Leaders); err != nil {
		return market.Company{}, err
	}
	if err := json.Unmarshal(row.Shareholders, &c.Shareholders); err != nil {
		return market.Company{}, err
	}
	c.Leaders, c.Shareholders = nonNil(c.Leaders), nonNil(c.Shareholders)
	return c, nil
}

// Summaries returns sector and shares of every profile.
func (r *CompanyRepository) Summaries(ctx context.Context) (map[string]market.CompanySummary, error) {
	rows, err := sqlc.New(r.pool).ListCompanySummaries(ctx)
	if err != nil {
		return nil, err
	}
	m := make(map[string]market.CompanySummary, len(rows))
	for _, row := range rows {
		m[row.Symbol] = market.CompanySummary{Sector: row.Sector, Shares: row.SharesOutstanding}
	}
	return m, nil
}
