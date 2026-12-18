// Package application holds market-data use cases: reading the cache (API) and syncing it (worker).
package application

import (
	"context"
	"errors"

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

// Series returns cached candles. 1M and 1Y are built here from the stored monthly series and the daily one.
func (q *Query) Series(ctx context.Context, typ, symbol, resolution string) (market.Series, error) {
	if resolution != "1M" && resolution != "1Y" {
		return q.cache.GetSeries(ctx, typ, symbol, resolution)
	}
	m, err := q.monthly(ctx, typ, symbol)
	if err != nil || resolution == "1M" {
		return m, err
	}
	m.Resolution, m.Candles = "1Y", market.Aggregate(m.Candles, "1Y")
	return m, nil
}

// monthly returns the stored monthly series with its months that the daily series covers fully replaced,
// so the current month follows the latest daily bar. Nothing is saved.
func (q *Query) monthly(ctx context.Context, typ, symbol string) (market.Series, error) {
	stored, err := q.cache.GetSeries(ctx, typ, symbol, "1M")
	if err != nil {
		return market.Series{}, err
	}
	daily, err := q.cache.GetSeries(ctx, typ, symbol, "1D")
	if errors.Is(err, market.ErrNoData) {
		return stored, nil
	}
	if err != nil {
		return market.Series{}, err
	}
	fresh := market.Aggregate(daily.Candles, "1M")
	if len(fresh) < 2 { // the first month may be cut, so nothing is known to be whole
		return stored, nil
	}
	fresh = fresh[1:]
	from := market.MonthKey(fresh[0].Time)
	merged := make([]market.Candle, 0, len(stored.Candles)+len(fresh))
	for _, c := range stored.Candles {
		if market.MonthKey(c.Time) < from {
			merged = append(merged, c)
		}
	}
	stored.Candles = append(merged, fresh...)
	if daily.FetchedAt.After(stored.FetchedAt) {
		stored.FetchedAt = daily.FetchedAt
	}
	return stored, nil
}
