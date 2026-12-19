package application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

const (
	eodMaxTries = 3                   // attempts per symbol per target day
	eodLookback = 60 * 24 * time.Hour // enough for 20 trading bars
)

// EODSyncer sweeps the whole listing once per trading day, one daily-OHLC call per symbol, slowly.
// Progress lives in the store, so a restart resumes. Worker only; a single goroutine drives it.
type EODSyncer struct {
	src     out.MarketDataSource
	store   out.EODStore
	catalog out.CatalogCache
	series  out.MarketCache
	now     func() time.Time

	target string         // the day the failure counts belong to
	tries  map[string]int // failed attempts per symbol for target
}

// NewEODSyncer builds the worker-side sweep.
func NewEODSyncer(src out.MarketDataSource, store out.EODStore, catalog out.CatalogCache, series out.MarketCache) *EODSyncer {
	return &EODSyncer{src: src, store: store, catalog: catalog, series: series, now: time.Now, tries: map[string]int{}}
}

// Target is the day of the newest VNINDEX daily bar in the cache, or "" while there is none.
func (s *EODSyncer) Target(ctx context.Context) (string, error) {
	ser, err := s.series.GetSeries(ctx, "INDEX", "VNINDEX", "1D")
	if errors.Is(err, market.ErrNoData) || err == nil && len(ser.Candles) == 0 {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return ser.Candles[len(ser.Candles)-1].Time.In(market.VNZone).Format("2006-01-02"), nil
}

// eodRank orders the sweep: VN100 members, HNX30 members, then HOSE, HNX, UPCOM.
func eodRank(it market.Instrument) int {
	switch {
	case slices.Contains(it.Indices, "VN100"):
		return 0
	case slices.Contains(it.Indices, "HNX30"):
		return 1
	}
	m := slices.Index([]string{"STO", "STX", "UPX"}, it.MarketID)
	if m < 0 {
		m = 3
	}
	return 2 + m
}

// Next returns the symbol to scan for target and how many symbols are still open (including it).
// Symbols already scanned for target are skipped; failed ones come after the untried and are given up
// after eodMaxTries. symbol is "" when nothing is left.
func (s *EODSyncer) Next(ctx context.Context, target string) (symbol string, remaining int, err error) {
	if target != s.target {
		s.target, s.tries = target, map[string]int{}
	}
	items, err := s.catalog.GetCatalog(ctx)
	if err != nil {
		if errors.Is(err, market.ErrNoData) {
			return "", 0, nil
		}
		return "", 0, err
	}
	done, err := s.store.GetEODs(ctx)
	if err != nil {
		return "", 0, err
	}
	var todo []market.Instrument
	for _, it := range items {
		if done[it.Symbol].ScannedFor != target && s.tries[it.Symbol] < eodMaxTries {
			todo = append(todo, it)
		}
	}
	if len(todo) == 0 {
		return "", 0, nil
	}
	slices.SortFunc(todo, func(a, b market.Instrument) int {
		if d := s.tries[a.Symbol] - s.tries[b.Symbol]; d != 0 {
			return d
		}
		if d := eodRank(a) - eodRank(b); d != 0 {
			return d
		}
		return strings.Compare(a.Symbol, b.Symbol)
	})
	return todo[0].Symbol, len(todo), nil
}

// SyncOne fetches the daily bars of one symbol and stores its summary. A rate-limit error
// (market.ErrRateLimited) is returned as is and does not count as a failed attempt.
func (s *EODSyncer) SyncOne(ctx context.Context, symbol, target string) error {
	now := s.now()
	candles, err := s.src.OHLC(ctx, "STOCK", symbol, "1D", now.Add(-eodLookback), now)
	if err != nil {
		if !errors.Is(err, market.ErrRateLimited) {
			s.tries[symbol]++
		}
		return fmt.Errorf("fetch eod %s: %w", symbol, err)
	}
	return s.store.SaveEOD(ctx, market.SummarizeEOD(symbol, target, candles))
}
