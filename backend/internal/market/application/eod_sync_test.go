package application

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	market "stock-analysis/backend/internal/market/domain"
)

type memEOD struct{ m map[string]market.EOD }

func newMemEOD() *memEOD { return &memEOD{m: map[string]market.EOD{}} }

func (s *memEOD) SaveEOD(_ context.Context, e market.EOD) error { s.m[e.Symbol] = e; return nil }
func (s *memEOD) GetEODs(context.Context) (map[string]market.EOD, error) {
	out := make(map[string]market.EOD, len(s.m))
	for k, v := range s.m {
		out[k] = v
	}
	return out, nil
}

// ohlcSource answers daily bars per symbol; errs[symbol] is returned (and consumed) first.
type ohlcSource struct {
	fakeSource
	errs  map[string][]error
	calls []string
}

func (o *ohlcSource) OHLC(_ context.Context, typ, symbol, res string, _, _ time.Time) ([]market.Candle, error) {
	if typ != "STOCK" || res != "1D" {
		panic("unexpected series " + typ + res)
	}
	o.calls = append(o.calls, symbol)
	if q := o.errs[symbol]; len(q) > 0 {
		o.errs[symbol] = q[1:]
		if q[0] != nil {
			return nil, q[0]
		}
	}
	return []market.Candle{{Time: time.Date(2026, 12, 17, 0, 0, 0, 0, market.VNZone), Close: 10, Volume: 100}}, nil
}

func eodFixture(items []market.Instrument) (*EODSyncer, *ohlcSource, *memEOD) {
	src, store := &ohlcSource{errs: map[string][]error{}}, newMemEOD()
	return NewEODSyncer(src, store, &memCatalog{items: items}, newMemCache()), src, store
}

var eodItems = []market.Instrument{
	{Symbol: "AAA", MarketID: "UPX"},
	{Symbol: "BBB", MarketID: "STX"},
	{Symbol: "CCC", MarketID: "STO"},
	{Symbol: "DDD", MarketID: "STO", Indices: []string{"VN100"}},
	{Symbol: "EEE", MarketID: "STX", Indices: []string{"HNX30"}},
	{Symbol: "FFF", MarketID: "STO", Indices: []string{"VN30", "VN100"}},
	{Symbol: "ABC", MarketID: "UPX"},
}

// drain runs the sweep the way the worker does and returns the symbols in call order.
func drain(t *testing.T, s *EODSyncer, target string) []string {
	t.Helper()
	var order []string
	for i := 0; i < 100; i++ {
		sym, _, err := s.Next(context.Background(), target)
		if err != nil {
			t.Fatal(err)
		}
		if sym == "" {
			return order
		}
		order = append(order, sym)
		_ = s.SyncOne(context.Background(), sym, target)
	}
	t.Fatal("sweep does not end")
	return nil
}

func TestEODSweepOrderAndResume(t *testing.T) {
	s, src, store := eodFixture(eodItems)
	sym, left, err := s.Next(context.Background(), "2026-12-17")
	if err != nil || sym != "DDD" || left != 7 {
		t.Fatalf("first: %q %d %v", sym, left, err)
	}
	// VN100 (DDD, FFF), HNX30 (EEE), HOSE (CCC), HNX (BBB), UPCOM alphabetically (AAA, ABC).
	want := []string{"DDD", "FFF", "EEE", "CCC", "BBB", "AAA", "ABC"}
	if got := drain(t, s, "2026-12-17"); !reflect.DeepEqual(got, want) {
		t.Fatalf("order %v", got)
	}
	if e := store.m["DDD"]; e.ScannedFor != "2026-12-17" || e.Day != "2026-12-17" || e.Close != 10 {
		t.Fatalf("stored %+v", e)
	}

	// Done for the day: nothing more. A restart (new syncer, same store) does not scan again.
	s2 := NewEODSyncer(src, store, &memCatalog{items: eodItems}, newMemCache())
	if sym, left, _ := s2.Next(context.Background(), "2026-12-17"); sym != "" || left != 0 {
		t.Fatalf("done: %q %d", sym, left)
	}
	// The next day starts over.
	if sym, left, _ := s2.Next(context.Background(), "2026-12-18"); sym != "DDD" || left != 7 {
		t.Fatalf("next day: %q %d", sym, left)
	}

	// Resume: only the unscanned remainder, in the same order.
	s3, src3, store3 := eodFixture(eodItems)
	for _, sym := range []string{"DDD", "FFF", "EEE"} {
		store3.m[sym] = market.EOD{Symbol: sym, ScannedFor: "2026-12-17"}
	}
	if got := drain(t, s3, "2026-12-17"); !reflect.DeepEqual(got, []string{"CCC", "BBB", "AAA", "ABC"}) {
		t.Fatalf("resume %v", got)
	}
	if len(src3.calls) != 4 {
		t.Fatalf("calls %v", src3.calls)
	}
}

func TestEODRetryThenGiveUp(t *testing.T) {
	boom := errors.New("boom")
	s, src, store := eodFixture(eodItems[:3]) // AAA(UPX) BBB(STX) CCC(STO)
	src.errs["CCC"] = []error{boom}           // fails once, then works
	src.errs["BBB"] = []error{boom, boom, boom, boom}
	got := drain(t, s, "2026-12-17")
	// CCC first fails, the others go on, then the failed ones return; BBB is dropped after 3 attempts.
	want := []string{"CCC", "BBB", "AAA", "CCC", "BBB", "BBB"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("order %v", got)
	}
	if _, ok := store.m["BBB"]; ok || store.m["CCC"].ScannedFor == "" {
		t.Fatalf("stored %v", store.m)
	}
	// A new target day forgets the failures.
	if sym, _, _ := s.Next(context.Background(), "2026-12-18"); sym != "CCC" {
		t.Fatalf("new day: %q", sym)
	}
}

func TestEODRateLimitDoesNotCountAsFailure(t *testing.T) {
	s, src, _ := eodFixture(eodItems[2:3])
	limited := fmt.Errorf("%w: http 429", market.ErrRateLimited)
	src.errs["CCC"] = []error{limited, limited, limited, limited}
	for i := 0; i < 5; i++ {
		sym, _, _ := s.Next(context.Background(), "2026-12-17")
		if sym != "CCC" {
			t.Fatalf("attempt %d: %q", i, sym)
		}
		if err := s.SyncOne(context.Background(), sym, "2026-12-17"); i < 4 && !errors.Is(err, market.ErrRateLimited) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	if sym, _, _ := s.Next(context.Background(), "2026-12-17"); sym != "" {
		t.Fatalf("done: %q", sym)
	}
}

func TestEODTargetAndNoCatalog(t *testing.T) {
	cache := newMemCache()
	s := NewEODSyncer(&ohlcSource{}, newMemEOD(), &memCatalog{}, cache)
	if d, err := s.Target(context.Background()); d != "" || err != nil {
		t.Fatalf("no candle: %q %v", d, err)
	}
	if sym, left, err := s.Next(context.Background(), "2026-12-17"); sym != "" || left != 0 || err != nil {
		t.Fatalf("no catalog: %q %d %v", sym, left, err)
	}
	_ = cache.SaveSeries(context.Background(), market.Series{Symbol: "VNINDEX", Resolution: "1D", Candles: []market.Candle{
		{Time: time.Date(2026, 12, 16, 0, 0, 0, 0, market.VNZone)}, {Time: time.Date(2026, 12, 17, 0, 0, 0, 0, market.VNZone)},
	}}, time.Hour)
	if d, _ := s.Target(context.Background()); d != "2026-12-17" {
		t.Fatalf("target %q", d)
	}
}
