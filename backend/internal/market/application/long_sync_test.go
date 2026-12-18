package application

import (
	"context"
	"errors"
	"testing"
	"time"

	market "stock-analysis/backend/internal/market/domain"
)

// yearSource serves daily bars per calendar year and records which years were asked for.
type yearSource struct {
	bars    map[int][]market.Candle
	failYr  int
	failErr error
	asked   []int
	badRes  bool
}

func (s *yearSource) LatestIndex(context.Context, string) (market.IndexSnapshot, error) {
	return market.IndexSnapshot{}, market.ErrNoData
}

func (s *yearSource) OHLC(_ context.Context, _, _, res string, from, _ time.Time) ([]market.Candle, error) {
	if res != "1D" {
		s.badRes = true
	}
	y := from.In(market.VNZone).Year()
	s.asked = append(s.asked, y)
	if y == s.failYr {
		return nil, s.failErr
	}
	return s.bars[y], nil
}

var longNow = time.Date(2026, 12, 19, 10, 0, 0, 0, market.VNZone)

func newLong(src *yearSource, cache *memCache, symbols ...string) *LongSyncer {
	s := NewLongSyncer(src, newMemStocks(symbols...), cache)
	s.now = func() time.Time { return longNow }
	s.sleep = func(context.Context, time.Duration) {}
	return s
}

func TestLongSyncStopsAtFirstEmptyYear(t *testing.T) {
	src := &yearSource{bars: map[int][]market.Candle{
		2026: {dayBar(2026, 12, 1, 10), dayBar(2026, 12, 2, 12)},
		2025: {dayBar(2025, 12, 31, 8)},
	}}
	cache := newMemCache()
	if err := newLong(src, cache, "FPT").SyncOne(context.Background(), "FPT"); err != nil {
		t.Fatal(err)
	}
	if len(src.asked) != 3 || src.asked[0] != 2026 || src.asked[2] != 2024 || src.badRes {
		t.Fatalf("asked %v", src.asked)
	}
	got := cache.ser["FPT1M"]
	if got.Resolution != "1M" || got.Type != "STOCK" || len(got.Candles) != 2 || !got.FetchedAt.Equal(longNow) {
		t.Fatalf("%+v", got)
	}
	if got.Candles[1].Open != 10 || got.Candles[1].Close != 12 {
		t.Fatalf("december %+v", got.Candles[1])
	}
}

func TestLongSyncEmptyCurrentYearInJanuaryIsNotTheEnd(t *testing.T) {
	src := &yearSource{bars: map[int][]market.Candle{2025: {dayBar(2025, 12, 30, 8)}}}
	cache := newMemCache()
	s := newLong(src, cache, "FPT")
	s.now = func() time.Time { return time.Date(2026, 1, 1, 9, 0, 0, 0, market.VNZone) }
	if err := s.SyncOne(context.Background(), "FPT"); err != nil || len(cache.ser["FPT1M"].Candles) != 1 {
		t.Fatalf("err %v %+v", err, cache.ser)
	}
}

func TestLongSyncSavesNothingWhenAChunkFails(t *testing.T) {
	src := &yearSource{
		bars:   map[int][]market.Candle{2026: {dayBar(2026, 12, 1, 10)}, 2025: {dayBar(2025, 5, 2, 9)}, 2024: {dayBar(2024, 5, 2, 9)}},
		failYr: 2024, failErr: errors.New("boom"),
	}
	cache := newMemCache()
	s := newLong(src, cache, "FPT")
	if err := s.SyncOne(context.Background(), "FPT"); err == nil {
		t.Fatal("want the chunk error")
	}
	if len(cache.ser) != 0 {
		t.Fatalf("partial history was saved: %+v", cache.ser)
	}
	if s.tries["FPT"] != 1 {
		t.Fatalf("tries %v", s.tries)
	}
}

func TestLongSyncRateLimitIsNotAFailedTry(t *testing.T) {
	src := &yearSource{failYr: 2026, failErr: market.ErrRateLimited}
	s := newLong(src, newMemCache(), "FPT")
	if err := s.SyncOne(context.Background(), "FPT"); !errors.Is(err, market.ErrRateLimited) || s.tries["FPT"] != 0 {
		t.Fatalf("err %v tries %v", err, s.tries)
	}
}

func TestLongNextCapsTriesPerDayAndResetsNextDay(t *testing.T) {
	src := &yearSource{} // no bars at all: every build fails
	cache := newMemCache()
	s := newLong(src, cache, "FPT")
	for i := 0; i < longMaxTry; i++ {
		if sym, _ := s.Next(context.Background(), true); sym != "FPT" {
			t.Fatalf("try %d: next %q", i, sym)
		}
		if err := s.SyncOne(context.Background(), "FPT"); err == nil {
			t.Fatal("want failure")
		}
	}
	if sym, _ := s.Next(context.Background(), true); sym != "" {
		t.Fatalf("after %d tries got %q", longMaxTry, sym)
	}
	s.now = func() time.Time { return longNow.Add(24 * time.Hour) }
	if sym, _ := s.Next(context.Background(), true); sym != "FPT" {
		t.Fatalf("next day must retry, got %q", sym)
	}
}

func TestLongNextRefreshOnlyWhenClosedMissingAnyTime(t *testing.T) {
	cache := newMemCache()
	old := longNow.Add(-25 * time.Hour)
	cache.ser["FPT1M"] = market.Series{FetchedAt: old}
	cache.ser["HPG1M"] = market.Series{FetchedAt: longNow.Add(-26 * time.Hour)}
	cache.ser["VCB1M"] = market.Series{FetchedAt: longNow.Add(-time.Hour)}
	s := newLong(&yearSource{}, cache, "FPT", "HPG", "VCB", "ACB")
	ctx := context.Background()
	if sym, _ := s.Next(ctx, false); sym != "ACB" { // missing: any time
		t.Fatalf("open market: %q", sym)
	}
	cache.ser["ACB1M"] = market.Series{FetchedAt: longNow}
	if sym, _ := s.Next(ctx, false); sym != "" {
		t.Fatalf("trading: nothing may be refreshed, got %q", sym)
	}
	if sym, _ := s.Next(ctx, true); sym != "HPG" { // stalest first; VCB and ACB are fresh
		t.Fatalf("closed: %q", sym)
	}
}

func TestLongNextWithoutSymbols(t *testing.T) {
	s := NewLongSyncer(&yearSource{}, &memStocks{}, newMemCache())
	if sym, err := s.Next(context.Background(), true); sym != "" || err != nil {
		t.Fatalf("%q %v", sym, err)
	}
}
