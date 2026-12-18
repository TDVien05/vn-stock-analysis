package application

import (
	"context"
	"errors"
	market "stock-analysis/backend/internal/market/domain"
	"testing"
	"time"
)

func TestSyncLiveKeepsFresherStreamedStats(t *testing.T) {
	cache := newMemStocks("HPG")
	now := time.Now()
	_ = cache.SaveStats(context.Background(), market.TradeStats{Symbol: "HPG", Price: 30, Time: now}, time.Hour)
	older := market.TradeStats{Symbol: "HPG", Price: 29, Time: now.Add(-time.Minute)}
	s := NewStockSyncer(fakeStockSource{stats: older, quote: market.Quote{Symbol: "HPG", Time: now}}, cache, time.Hour)
	if err := s.SyncLive(context.Background(), "HPG"); err != nil {
		t.Fatal(err)
	}
	if got := cache.views["HPG"].Stats.Price; got != 30 {
		t.Fatalf("older REST stats overwrote the stream: %v", got)
	}
	if cache.views["HPG"].Quote == nil {
		t.Fatal("quote should be stored")
	}
}

func TestSyncLiveStoresWhenEmptyAndToleratesNoData(t *testing.T) {
	cache := newMemStocks("HPG")
	s := NewStockSyncer(fakeStockSource{stats: market.TradeStats{Symbol: "HPG", Price: 29, Time: time.Now()}}, cache, time.Hour)
	if err := s.SyncLive(context.Background(), "HPG"); err != nil {
		t.Fatal(err)
	}
	if v := cache.views["HPG"]; v.Stats == nil || len(v.Trades) != 1 {
		t.Fatalf("%+v", v)
	}
	s = NewStockSyncer(fakeStockSource{noData: true}, newMemStocks("HPG"), time.Hour)
	if err := s.SyncLive(context.Background(), "HPG"); err != nil {
		t.Fatalf("no data must not be an error: %v", err)
	}
}

func TestSyncStaticReportsRealErrors(t *testing.T) {
	s := NewStockSyncer(fakeStockSource{err: errors.New("boom")}, newMemStocks("HPG"), time.Hour)
	if err := s.SyncStatic(context.Background(), "HPG"); err == nil {
		t.Fatal("expected the instrument error")
	}
}
