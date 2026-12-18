package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

// SeriesSpec says which candles the worker keeps fresh.
type SeriesSpec struct {
	Type       string
	Symbol     string
	Resolution string
	Lookback   time.Duration
}

// Syncer copies upstream data into the cache. It runs in the worker only.
type Syncer struct {
	src   out.MarketDataSource
	cache out.MarketCache
	ttl   time.Duration
	now   func() time.Time
}

// NewSyncer builds the worker-side service. ttl is how long cached data stays readable.
func NewSyncer(src out.MarketDataSource, cache out.MarketCache, ttl time.Duration) *Syncer {
	return &Syncer{src: src, cache: cache, ttl: ttl, now: time.Now}
}

// SyncIndex fetches and caches the latest snapshot of one index.
// When upstream has nothing (market closed for days), the previous cache entry is kept.
func (s *Syncer) SyncIndex(ctx context.Context, name string) error {
	snap, err := s.src.LatestIndex(ctx, name)
	if errors.Is(err, market.ErrNoData) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("fetch index %s: %w", name, err)
	}
	// Never replace a fresher (streamed) snapshot with an older REST one.
	if cur, err := s.cache.GetIndex(ctx, name); err == nil && cur.Time.After(snap.Time) {
		return nil
	}
	snap.FetchedAt = s.now()
	return s.cache.SaveIndex(ctx, snap, s.ttl)
}

// SyncSeries fetches and caches candles for one spec.
func (s *Syncer) SyncSeries(ctx context.Context, spec SeriesSpec) error {
	now := s.now()
	candles, err := s.src.OHLC(ctx, spec.Type, spec.Symbol, spec.Resolution, now.Add(-spec.Lookback), now)
	if err != nil {
		return fmt.Errorf("fetch ohlc %s %s: %w", spec.Symbol, spec.Resolution, err)
	}
	if len(candles) == 0 {
		return nil
	}
	return s.cache.SaveSeries(ctx, market.Series{
		Type: spec.Type, Symbol: spec.Symbol, Resolution: spec.Resolution, Candles: candles, FetchedAt: now,
	}, s.ttl)
}
