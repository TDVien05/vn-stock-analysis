package out

import (
	"context"
	"time"

	market "stock-analysis/backend/internal/market/domain"
)

// CompanyStore keeps the imported company profiles.
type CompanyStore interface {
	// ReplaceMany replaces the whole profile of each company, in one transaction.
	ReplaceMany(ctx context.Context, cs []market.Company, importedBy string, at time.Time) error
	// Get returns market.ErrNoData when the symbol has no profile.
	Get(ctx context.Context, symbol string) (market.Company, error)
	Summaries(ctx context.Context) (map[string]market.CompanySummary, error)
}

// CompanyCache is the cache-aside layer in front of CompanyStore. Gets return market.ErrNoData on a miss.
type CompanyCache interface {
	GetSummaries(ctx context.Context) (map[string]market.CompanySummary, error)
	SaveSummaries(ctx context.Context, s map[string]market.CompanySummary, ttl time.Duration) error
	GetCompany(ctx context.Context, symbol string) (market.Company, error)
	SaveCompany(ctx context.Context, c market.Company, ttl time.Duration) error
	// Invalidate drops the summary and the given symbols.
	Invalidate(ctx context.Context, symbols []string) error
}
