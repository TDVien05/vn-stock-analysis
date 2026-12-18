package application

import (
	"context"
	"errors"
	"slices"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/market/port/out"
)

// StockQuery implements in.StockQuery by reading the cache only.
type StockQuery struct {
	cache   out.StockCache
	catalog *CatalogService
	queue   out.TrackQueue
	series  out.MarketCache
}

var _ in.StockQuery = (*StockQuery)(nil)

// NewStockQuery returns the read-side stock service.
func NewStockQuery(cache out.StockCache) *StockQuery { return &StockQuery{cache: cache} }

// WithTracking lets the API accept symbols that are listed but not tracked yet: they are queued for
// the worker (which alone talks to the provider) and answered as pending until data arrives.
func (q *StockQuery) WithTracking(c *CatalogService, queue out.TrackQueue) *StockQuery {
	q.catalog, q.queue = c, queue
	return q
}

// WithDailySeries lets views carry the previous session's close, read from the cached daily candles.
func (q *StockQuery) WithDailySeries(c out.MarketCache) *StockQuery {
	q.series = c
	return q
}

// fill adds PreviousClose. Missing candles only leave it unknown.
func (q *StockQuery) fill(ctx context.Context, v *market.StockView) {
	if q.series == nil || v.Stats == nil {
		return
	}
	s, err := q.series.GetSeries(ctx, "STOCK", v.Symbol, "1D")
	if err != nil {
		return
	}
	v.PreviousClose = market.CloseBefore(s.Candles, v.Stats.Time)
}

// Tracked lists tracked symbols; a symbol with nothing cached yet is still listed (as an empty view).
func (q *StockQuery) Tracked(ctx context.Context) ([]market.StockView, error) {
	symbols, err := q.cache.GetSymbols(ctx)
	if errors.Is(err, market.ErrNoData) {
		return []market.StockView{}, nil
	}
	if err != nil {
		return nil, err
	}
	views := make([]market.StockView, 0, len(symbols))
	for _, s := range symbols {
		v, err := q.cache.GetStock(ctx, s)
		if err != nil && !errors.Is(err, market.ErrNoData) {
			return nil, err
		}
		v.Symbol = s
		q.fill(ctx, &v)
		views = append(views, v)
	}
	return views, nil
}

// Stock returns one symbol. A tracked symbol is touched so a dynamic one stays tracked while viewed.
// A listed but untracked symbol is queued and returned pending; an unknown one is ErrNotTracked.
func (q *StockQuery) Stock(ctx context.Context, symbol string) (market.StockView, error) {
	symbols, err := q.cache.GetSymbols(ctx)
	if err != nil && !errors.Is(err, market.ErrNoData) {
		return market.StockView{}, err
	}
	if slices.Contains(symbols, symbol) {
		q.touch(ctx, symbol)
		v, err := q.cache.GetStock(ctx, symbol)
		v.Symbol = symbol
		q.fill(ctx, &v)
		return v, err
	}
	if q.catalog == nil || q.queue == nil {
		return market.StockView{}, market.ErrNotTracked
	}
	inst, err := q.catalog.Lookup(ctx, symbol)
	if err != nil {
		return market.StockView{}, market.ErrNotTracked
	}
	q.touch(ctx, symbol)
	return market.StockView{Symbol: symbol, Instrument: &inst, Pending: true}, nil
}

func (q *StockQuery) touch(ctx context.Context, symbol string) {
	if q.queue != nil {
		_ = q.queue.Touch(ctx, symbol) // best effort: a failed touch only delays tracking
	}
}
