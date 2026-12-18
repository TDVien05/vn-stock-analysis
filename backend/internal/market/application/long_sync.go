package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

const (
	longYears   = 9                  // history reaches back to 1 January of (this year - longYears)
	longMaxTry  = 3                  // failed builds per symbol per day
	longRefresh = 24 * time.Hour     // age at which a stored series is rebuilt (market closed only)
	longTTL     = 7 * 24 * time.Hour // stored series lifetime
	longPace    = time.Second        // pause before each REST call so live polling is not starved
)

var errNoLongData = errors.New("no daily bars")

// LongSyncer keeps a monthly series (resolution "1M") per tracked stock, built from daily bars fetched
// one calendar year at a time. Worker only; one goroutine drives it.
type LongSyncer struct {
	src    out.MarketDataSource
	stocks out.StockCache
	cache  out.MarketCache
	now    func() time.Time
	sleep  func(context.Context, time.Duration) // replaced in tests

	day   string         // the Vietnam day the failure counts belong to
	tries map[string]int // failed builds per symbol on day
}

// NewLongSyncer builds the worker-side monthly history service.
func NewLongSyncer(src out.MarketDataSource, stocks out.StockCache, cache out.MarketCache) *LongSyncer {
	return &LongSyncer{src: src, stocks: stocks, cache: cache, now: time.Now, tries: map[string]int{}, sleep: func(ctx context.Context, d time.Duration) {
		select {
		case <-ctx.Done():
		case <-time.After(d):
		}
	}}
}

// Next picks the tracked symbol to build: one with no stored series first, else the stalest one older
// than a day when refresh is allowed (the market is closed). "" means nothing is due.
func (s *LongSyncer) Next(ctx context.Context, refresh bool) (string, error) {
	now := s.now()
	if d := now.In(market.VNZone).Format("2006-01-02"); d != s.day {
		s.day, s.tries = d, map[string]int{}
	}
	symbols, err := s.stocks.GetSymbols(ctx)
	if errors.Is(err, market.ErrNoData) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var stalest string
	var oldest time.Time
	for _, sym := range symbols {
		if s.tries[sym] >= longMaxTry {
			continue
		}
		ser, err := s.cache.GetSeries(ctx, "STOCK", sym, "1M")
		if errors.Is(err, market.ErrNoData) {
			return sym, nil
		}
		if err != nil {
			return "", err
		}
		if refresh && now.Sub(ser.FetchedAt) > longRefresh && (stalest == "" || ser.FetchedAt.Before(oldest)) {
			stalest, oldest = sym, ser.FetchedAt
		}
	}
	return stalest, nil
}

// SyncOne rebuilds the monthly series of one symbol. Nothing is saved unless every chunk succeeded. A
// rate-limit error (market.ErrRateLimited) is returned as is and does not count as a failed attempt.
func (s *LongSyncer) SyncOne(ctx context.Context, symbol string) error {
	now := s.now()
	first := now.In(market.VNZone).Year() - longYears
	var daily []market.Candle
	for y := now.In(market.VNZone).Year(); y >= first; y-- {
		s.sleep(ctx, longPace)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		from := time.Date(y, 1, 1, 0, 0, 0, 0, market.VNZone)
		to := time.Date(y+1, 1, 1, 0, 0, 0, 0, market.VNZone)
		if to.After(now) {
			to = now
		}
		chunk, err := s.src.OHLC(ctx, "STOCK", symbol, "1D", from, to)
		if err != nil {
			if !errors.Is(err, market.ErrRateLimited) {
				s.tries[symbol]++
			}
			return fmt.Errorf("fetch long history %s %d: %w", symbol, y, err)
		}
		// An empty year ends the walk (not listed yet), except the current one, which is empty in early January.
		if len(chunk) == 0 && (len(daily) > 0 || y < now.In(market.VNZone).Year()) {
			break
		}
		daily = append(daily, chunk...)
	}
	months := market.Aggregate(daily, "1M")
	if len(months) == 0 {
		s.tries[symbol]++
		return fmt.Errorf("build long history %s: %w", symbol, errNoLongData)
	}
	err := s.cache.SaveSeries(ctx, market.Series{Type: "STOCK", Symbol: symbol, Resolution: "1M", Candles: months, FetchedAt: now}, longTTL)
	if err != nil {
		s.tries[symbol]++ // or the worker would refetch ten years in a loop while Redis refuses writes
	}
	return err
}
