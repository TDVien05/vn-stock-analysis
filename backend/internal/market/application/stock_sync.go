package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

// recentTradesKept is how many matches the cache keeps per symbol.
const recentTradesKept = 50

// StockSyncer copies per-symbol data from upstream into the cache. Worker only.
type StockSyncer struct {
	src   out.StockSource
	cache out.StockCache
	ttl   time.Duration
	now   func() time.Time
}

// NewStockSyncer builds the worker-side stock service.
func NewStockSyncer(src out.StockSource, cache out.StockCache, ttl time.Duration) *StockSyncer {
	return &StockSyncer{src: src, cache: cache, ttl: ttl, now: time.Now}
}

// PublishSymbols stores the tracked list so the API knows which symbols exist.
func (s *StockSyncer) PublishSymbols(ctx context.Context, symbols []string) error {
	return s.cache.SaveSymbols(ctx, symbols, s.ttl)
}

// SyncStatic refreshes what rarely changes: the instrument and the day's limits.
func (s *StockSyncer) SyncStatic(ctx context.Context, symbol string) error {
	var errs []error
	if v, err := s.src.Instrument(ctx, symbol); err == nil {
		errs = append(errs, s.cache.SaveInstrument(ctx, v, s.ttl))
	} else if !errors.Is(err, market.ErrNoData) {
		errs = append(errs, fmt.Errorf("instrument: %w", err))
	}
	if v, err := s.src.SecDef(ctx, symbol); err == nil {
		errs = append(errs, s.cache.SaveSecDef(ctx, v, s.ttl))
	} else if !errors.Is(err, market.ErrNoData) {
		errs = append(errs, fmt.Errorf("secdef: %w", err))
	}
	return errors.Join(errs...)
}

// SyncLive refreshes matches, the order book and foreign trading. One failing call does not stop the
// others, and older upstream data never replaces fresher streamed data.
func (s *StockSyncer) SyncLive(ctx context.Context, symbol string) error {
	cur, err := s.cache.GetStock(ctx, symbol)
	if err != nil && !errors.Is(err, market.ErrNoData) {
		return err
	}
	var errs []error

	trades, stats, err := s.src.LatestTrades(ctx, symbol)
	switch {
	case err == nil:
		if cur.Stats == nil || !cur.Stats.Time.After(stats.Time) {
			errs = append(errs, s.cache.SaveStats(ctx, stats, s.ttl), s.cache.ReplaceTrades(ctx, symbol, trades, s.ttl))
		}
	case !errors.Is(err, market.ErrNoData):
		errs = append(errs, fmt.Errorf("trades: %w", err))
	}

	q, err := s.src.LatestQuote(ctx, symbol)
	switch {
	case err == nil:
		if cur.Quote == nil || !cur.Quote.Time.After(q.Time) {
			errs = append(errs, s.cache.SaveQuote(ctx, q, s.ttl))
		}
	case !errors.Is(err, market.ErrNoData):
		errs = append(errs, fmt.Errorf("quote: %w", err))
	}

	f, err := s.src.LatestForeign(ctx, symbol)
	switch {
	case err == nil:
		errs = append(errs, s.cache.SaveForeign(ctx, f, s.ttl))
	case !errors.Is(err, market.ErrNoData):
		errs = append(errs, fmt.Errorf("foreign: %w", err))
	}
	return errors.Join(errs...)
}
