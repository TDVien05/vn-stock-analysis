package application

import (
	"context"
	"errors"
	market "stock-analysis/backend/internal/market/domain"
	"testing"
	"time"
)

func TestQueryReturnsNoDataBeforeFirstSync(t *testing.T) {
	_, err := NewQuery(newMemCache()).Series(context.Background(), "INDEX", "VNINDEX", "1D")
	if !errors.Is(err, market.ErrNoData) {
		t.Fatalf("want ErrNoData, got %v", err)
	}
}

func dayBar(y int, m time.Month, d int, c float64) market.Candle {
	return market.Candle{Time: time.Date(y, m, d, 0, 0, 0, 0, market.VNZone), Open: c, High: c + 1, Low: c - 1, Close: c, Volume: 10}
}

func TestSeriesMonthlyMergesDailyAndKeepsOlderStored(t *testing.T) {
	c := newMemCache()
	t0 := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	c.ser["FPT1M"] = market.Series{Type: "STOCK", Symbol: "FPT", Resolution: "1M", FetchedAt: t0, Candles: []market.Candle{
		dayBar(2026, 9, 1, 90), dayBar(2026, 10, 1, 100), dayBar(2026, 11, 3, 110), dayBar(2026, 12, 1, 120),
	}}
	// Daily history starts mid-October (cut first month) and holds the newest December bars.
	c.ser["FPT1D"] = market.Series{FetchedAt: t0.Add(time.Hour), Candles: []market.Candle{
		dayBar(2026, 10, 20, 1), dayBar(2026, 11, 2, 200), dayBar(2026, 11, 30, 210), dayBar(2026, 12, 2, 300), dayBar(2026, 12, 18, 310),
	}}
	got, err := NewQuery(c).Series(context.Background(), "STOCK", "FPT", "1M")
	if err != nil || got.Resolution != "1M" || len(got.Candles) != 4 {
		t.Fatalf("%+v err %v", got, err)
	}
	// Sep and Oct stay as stored (Oct is the cut month of the daily series), Nov and Dec follow the daily bars.
	if got.Candles[1].Close != 100 || got.Candles[2].Open != 200 || got.Candles[2].Close != 210 || got.Candles[3].Close != 310 {
		t.Fatalf("%+v", got.Candles)
	}
	if !got.FetchedAt.Equal(t0.Add(time.Hour)) {
		t.Fatalf("fetchedAt %s", got.FetchedAt)
	}
	if len(c.ser) != 2 {
		t.Fatal("the API must not save anything")
	}
	y, err := NewQuery(c).Series(context.Background(), "STOCK", "FPT", "1Y")
	if err != nil || y.Resolution != "1Y" || len(y.Candles) != 1 || y.Candles[0].Open != 90 || y.Candles[0].Close != 310 || y.Candles[0].Volume != 60 {
		t.Fatalf("%+v err %v", y, err)
	}
}

func TestSeriesMonthlyFallbacks(t *testing.T) {
	c := newMemCache()
	if _, err := NewQuery(c).Series(context.Background(), "STOCK", "FPT", "1M"); !errors.Is(err, market.ErrNoData) {
		t.Fatalf("no stored series must be ErrNoData, got %v", err)
	}
	c.ser["FPT1D"] = market.Series{Candles: []market.Candle{dayBar(2026, 12, 2, 1)}}
	if _, err := NewQuery(c).Series(context.Background(), "STOCK", "FPT", "1Y"); !errors.Is(err, market.ErrNoData) {
		t.Fatalf("daily alone must not make a monthly series, got %v", err)
	}
	c.ser["FPT1M"] = market.Series{Candles: []market.Candle{dayBar(2026, 11, 2, 5)}}
	got, err := NewQuery(c).Series(context.Background(), "STOCK", "FPT", "1M")
	if err != nil || len(got.Candles) != 1 || got.Candles[0].Close != 5 {
		t.Fatalf("one cut daily month must leave stored as is: %+v err %v", got, err)
	}
}
