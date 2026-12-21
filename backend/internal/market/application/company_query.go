package application

import (
	"context"
	"slices"
	"strings"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/market/port/out"
)

const companyCacheTTL = 24 * time.Hour

// CompanyService implements in.CompanyQuery: cache-aside over the store. A cache error is not an error
// for the caller; the database answers.
type CompanyService struct {
	store out.CompanyStore
	cache out.CompanyCache
}

var _ in.CompanyQuery = (*CompanyService)(nil)

// NewCompanyService builds the read side of the company profiles.
func NewCompanyService(store out.CompanyStore, cache out.CompanyCache) *CompanyService {
	return &CompanyService{store: store, cache: cache}
}

// Get returns one profile or market.ErrNoData.
func (s *CompanyService) Get(ctx context.Context, symbol string) (market.Company, error) {
	if c, err := s.cache.GetCompany(ctx, symbol); err == nil {
		return c, nil
	}
	c, err := s.store.Get(ctx, symbol)
	if err != nil {
		return market.Company{}, err
	}
	_ = s.cache.SaveCompany(ctx, c, companyCacheTTL)
	return c, nil
}

// Summaries returns sector and shares of every profiled symbol.
func (s *CompanyService) Summaries(ctx context.Context) (map[string]market.CompanySummary, error) {
	if m, err := s.cache.GetSummaries(ctx); err == nil {
		return m, nil
	}
	m, err := s.store.Summaries(ctx)
	if err != nil {
		return nil, err
	}
	_ = s.cache.SaveSummaries(ctx, m, companyCacheTTL)
	return m, nil
}

// Sectors counts symbols per sector: most symbols first, then by name.
func (s *CompanyService) Sectors(ctx context.Context) ([]market.SectorCount, error) {
	sums, err := s.Summaries(ctx)
	if err != nil {
		return nil, err
	}
	n := map[string]int{}
	for _, c := range sums {
		if c.Sector != nil {
			n[*c.Sector]++
		}
	}
	out := make([]market.SectorCount, 0, len(n))
	for k, v := range n {
		out = append(out, market.SectorCount{Sector: k, Count: v})
	}
	slices.SortFunc(out, func(a, b market.SectorCount) int {
		if a.Count != b.Count {
			return b.Count - a.Count
		}
		return strings.Compare(a.Sector, b.Sector)
	})
	return out, nil
}
