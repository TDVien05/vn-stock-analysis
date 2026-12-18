package application

import (
	"context"
	market "stock-analysis/backend/internal/market/domain"
	"testing"
	"time"
)

func TestSyncIndexCachesAndQueryReads(t *testing.T) {
	cache := newMemCache()
	s := NewSyncer(fakeSource{snap: market.IndexSnapshot{Name: "VNINDEX", Value: 1300}}, cache, time.Hour)
	if err := s.SyncIndex(context.Background(), "VNINDEX"); err != nil {
		t.Fatal(err)
	}
	got, err := NewQuery(cache).Index(context.Background(), "VNINDEX")
	if err != nil || got.Value != 1300 || got.FetchedAt.IsZero() {
		t.Fatalf("got %+v err %v", got, err)
	}
}

func TestSyncIndexKeepsOldValueWhenUpstreamHasNone(t *testing.T) {
	cache := newMemCache()
	cache.idx["VNINDEX"] = market.IndexSnapshot{Name: "VNINDEX", Value: 1200}
	s := NewSyncer(fakeSource{snapErr: market.ErrNoData}, cache, time.Hour)
	if err := s.SyncIndex(context.Background(), "VNINDEX"); err != nil {
		t.Fatal(err)
	}
	if cache.idx["VNINDEX"].Value != 1200 {
		t.Fatal("old snapshot must be kept")
	}
}

func TestSyncSeries(t *testing.T) {
	cache := newMemCache()
	s := NewSyncer(fakeSource{candles: []market.Candle{{Close: 1}}}, cache, time.Hour)
	if err := s.SyncSeries(context.Background(), SeriesSpec{Type: "INDEX", Symbol: "VNINDEX", Resolution: "1D", Lookback: time.Hour}); err != nil {
		t.Fatal(err)
	}
	if len(cache.ser["VNINDEX1D"].Candles) != 1 {
		t.Fatal("series not cached")
	}
}
