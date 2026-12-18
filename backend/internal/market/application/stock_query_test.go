package application

import (
	"context"
	"errors"
	market "stock-analysis/backend/internal/market/domain"
	"testing"
	"time"
)

func TestStockQueryPendingForListedUntrackedSymbol(t *testing.T) {
	cache := newMemStocks("HPG")
	q := &memQueue{}
	_ = cache.SaveStats(context.Background(), market.TradeStats{Symbol: "HPG", Price: 30, Time: time.Now()}, time.Hour)
	svc := NewStockQuery(cache).WithTracking(NewCatalogService(&memCatalog{items: sample}), q)
	ctx := context.Background()

	v, err := svc.Stock(ctx, "FPT")
	if err != nil || !v.Pending || v.Instrument == nil || v.Instrument.Symbol != "FPT" {
		t.Fatalf("pending view: %+v %v", v, err)
	}
	if _, queued := q.reqs["FPT"]; !queued {
		t.Fatal("listed symbol should be queued for the worker")
	}
	if _, err := svc.Stock(ctx, "ZZZ"); err != market.ErrNotTracked {
		t.Fatalf("unlisted symbol: %v", err)
	}
	if _, queued := q.reqs["ZZZ"]; queued {
		t.Fatal("unlisted symbols must never be queued")
	}
	if v, err := svc.Stock(ctx, "HPG"); err != nil || v.Pending {
		t.Fatalf("tracked symbol: %+v %v", v, err)
	}
	if _, queued := q.reqs["HPG"]; !queued {
		t.Fatal("viewing a tracked symbol keeps it alive")
	}
}

func TestStockQueryTrackedAndNotTracked(t *testing.T) {
	cache := newMemStocks("HPG", "FPT")
	_ = cache.SaveSecDef(context.Background(), market.SecDef{Symbol: "HPG", Reference: 1}, time.Hour)
	q := NewStockQuery(cache)

	list, err := q.Tracked(context.Background())
	if err != nil || len(list) != 2 || list[0].Symbol != "HPG" || list[0].SecDef == nil || list[1].SecDef != nil {
		t.Fatalf("%+v %v", list, err)
	}
	if _, err := q.Stock(context.Background(), "VCB"); !errors.Is(err, market.ErrNotTracked) {
		t.Fatalf("want ErrNotTracked, got %v", err)
	}
	if _, err := q.Stock(context.Background(), "FPT"); !errors.Is(err, market.ErrNoData) {
		t.Fatalf("tracked but empty must be ErrNoData, got %v", err)
	}
	if v, err := q.Stock(context.Background(), "HPG"); err != nil || v.SecDef == nil {
		t.Fatalf("%+v %v", v, err)
	}
}

func TestStockQueryAddsPreviousClose(t *testing.T) {
	ctx := context.Background()
	at := time.Date(2026, 12, 11, 7, 45, 0, 0, time.UTC)
	cache := newMemStocks("HPG")
	_ = cache.SaveStats(ctx, market.TradeStats{Symbol: "HPG", Price: 19.8, Time: at}, time.Hour)
	series := newMemCache()
	_ = series.SaveSeries(ctx, market.Series{Symbol: "HPG", Resolution: "1D", Candles: []market.Candle{
		{Time: at.AddDate(0, 0, -1), Close: 20.2}, {Time: at, Close: 19.8},
	}}, time.Hour)
	q := NewStockQuery(cache).WithDailySeries(series)

	one, err := q.Stock(ctx, "HPG")
	list, lerr := q.Tracked(ctx)
	if err != nil || lerr != nil || one.PreviousClose != 20.2 || list[0].PreviousClose != 20.2 {
		t.Fatalf("%v %v %v %+v", err, lerr, one.PreviousClose, list)
	}
}
