package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

// Ingestor applies realtime events in the worker: update the cache, then broadcast.
type Ingestor struct {
	cache  out.MarketCache
	stocks out.StockCache // optional: realtime per-symbol data
	pub    out.MarketPublisher
	ttl    time.Duration
	now    func() time.Time
}

// NewIngestor builds the worker-side realtime service.
func NewIngestor(cache out.MarketCache, pub out.MarketPublisher, ttl time.Duration) *Ingestor {
	return &Ingestor{cache: cache, pub: pub, ttl: ttl, now: time.Now}
}

// WithStocks enables caching of realtime per-symbol events (matches and order book).
func (i *Ingestor) WithStocks(c out.StockCache) *Ingestor {
	i.stocks = c
	return i
}

// Handle stores and publishes one event.
func (i *Ingestor) Handle(ctx context.Context, e market.Event) error {
	switch {
	case e.Kind == market.EventIndex && e.Index != nil:
		if e.Index.Name == "" {
			return nil
		}
		e.Index.FetchedAt = i.now()
		if err := i.cache.SaveIndex(ctx, *e.Index, i.ttl); err != nil {
			return fmt.Errorf("save index: %w", err)
		}
	case e.Kind == market.EventCandle && e.Candle != nil:
		if err := i.upsertCandle(ctx, *e.Candle); err != nil {
			return fmt.Errorf("save candle: %w", err)
		}
	case e.Kind == market.EventTrade && e.Tick != nil:
		if i.stocks != nil {
			t := e.Tick
			if err := i.stocks.SaveStats(ctx, t.Stats, i.ttl); err != nil {
				return fmt.Errorf("save stats: %w", err)
			}
			if err := i.stocks.AddTrade(ctx, t.Stats.Symbol, t.Trade, recentTradesKept, i.ttl); err != nil {
				return fmt.Errorf("save trade: %w", err)
			}
		}
	case e.Kind == market.EventQuote && e.Quote != nil:
		if i.stocks != nil {
			if err := i.stocks.SaveQuote(ctx, *e.Quote, i.ttl); err != nil {
				return fmt.Errorf("save quote: %w", err)
			}
		}
	default:
		return nil
	}
	return i.pub.Publish(ctx, e)
}

// upsertCandle merges a live candle into the cached history. Without cached history it does
// nothing: the REST sync creates the series, and the live candle is still broadcast.
func (i *Ingestor) upsertCandle(ctx context.Context, u market.CandleUpdate) error {
	if !market.DNSEResolution(u.Resolution) { // never touch locally aggregated series
		return nil
	}
	s, err := i.cache.GetSeries(ctx, u.Type, u.Symbol, u.Resolution)
	if errors.Is(err, market.ErrNoData) {
		return nil
	}
	if err != nil {
		return err
	}
	s.Candles = MergeCandle(s.Candles, u.Candle, u.Resolution)
	s.FetchedAt = i.now()
	return i.cache.SaveSeries(ctx, s, i.ttl)
}

var ictZone = time.FixedZone("ICT", 7*3600)

func sameBar(a, b time.Time, resolution string) bool {
	if resolution == "1D" {
		// REST and streaming may stamp a daily bar at different times of that day.
		ay, am, ad := a.In(ictZone).Date()
		by, bm, bd := b.In(ictZone).Date()
		return ay == by && am == bm && ad == bd
	}
	return a.Equal(b)
}

// MergeCandle replaces the bar with the same start time or appends a newer one; older bars are ignored.
func MergeCandle(candles []market.Candle, c market.Candle, resolution string) []market.Candle {
	for idx := len(candles) - 1; idx >= 0; idx-- {
		if sameBar(candles[idx].Time, c.Time, resolution) {
			c.Time = candles[idx].Time // keep the stored stamp so the chart axis stays consistent
			candles[idx] = c
			return candles
		}
		if candles[idx].Time.Before(c.Time) {
			break
		}
	}
	if len(candles) > 0 && c.Time.Before(candles[len(candles)-1].Time) {
		return candles
	}
	return append(candles, c)
}
