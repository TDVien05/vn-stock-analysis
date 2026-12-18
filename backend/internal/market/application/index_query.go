// Package application holds market-data use cases: reading the cache (API) and syncing it (worker).
package application

import (
	"context"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/market/port/out"
)

// Query implements in.MarketQuery by reading the cache only (CLAUDE.md: user requests never reach DNSE).
type Query struct{ cache out.MarketCache }

var _ in.MarketQuery = (*Query)(nil)

// NewQuery returns the read-side service.
func NewQuery(cache out.MarketCache) *Query { return &Query{cache: cache} }

// Index returns the cached snapshot of an index.
func (q *Query) Index(ctx context.Context, name string) (market.IndexSnapshot, error) {
	return q.cache.GetIndex(ctx, name)
}

// Series returns cached candles.
func (q *Query) Series(ctx context.Context, typ, symbol, resolution string) (market.Series, error) {
	return q.cache.GetSeries(ctx, typ, symbol, resolution)
}
