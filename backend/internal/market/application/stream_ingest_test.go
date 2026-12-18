package application

import (
	"context"
	market "stock-analysis/backend/internal/market/domain"
	"testing"
	"time"
)

func TestIngestTradeAndQuoteUpdateStockCache(t *testing.T) {
	stocks, pub := newMemStocks("HPG"), &capturePub{}
	ing := NewIngestor(newMemCache(), pub, time.Hour).WithStocks(stocks)
	tick := market.Tick{Stats: market.TradeStats{Symbol: "HPG", Price: 26.8, TotalVolume: 10}, Trade: market.Trade{Price: 26.8, Quantity: 5}}
	if err := ing.Handle(context.Background(), market.Event{Kind: market.EventTrade, Tick: &tick}); err != nil {
		t.Fatal(err)
	}
	q := market.Quote{Symbol: "HPG", Bids: []market.Level{{Price: 26.75, Quantity: 1}}}
	if err := ing.Handle(context.Background(), market.Event{Kind: market.EventQuote, Quote: &q}); err != nil {
		t.Fatal(err)
	}
	v := stocks.views["HPG"]
	if v.Stats == nil || v.Stats.Price != 26.8 || len(v.Trades) != 1 || v.Quote == nil || len(pub.got) != 2 {
		t.Fatalf("%+v published=%d", v, len(pub.got))
	}
}

func TestIngestIndexSavesAndPublishes(t *testing.T) {
	cache, pub := newMemCache(), &capturePub{}
	ing := NewIngestor(cache, pub, time.Hour)
	ev := market.Event{Kind: market.EventIndex, Index: &market.IndexSnapshot{Name: "VNINDEX", Value: 1669.38}}
	if err := ing.Handle(context.Background(), ev); err != nil {
		t.Fatal(err)
	}
	if got, _ := cache.GetIndex(context.Background(), "VNINDEX"); got.Value != 1669.38 || got.FetchedAt.IsZero() {
		t.Fatalf("cache %+v", got)
	}
	if len(pub.got) != 1 {
		t.Fatalf("published %d", len(pub.got))
	}
}

func TestIngestCandleMergesDailyBarAcrossTimestamps(t *testing.T) {
	cache, pub := newMemCache(), &capturePub{}
	_ = cache.SaveSeries(context.Background(), market.Series{Type: "INDEX", Symbol: "VNINDEX", Resolution: "1D",
		Candles: []market.Candle{{Time: day(9, 0), Close: 1}, {Time: day(10, 0), Close: 2}}}, time.Hour)
	ing := NewIngestor(cache, pub, time.Hour)
	// Same ICT day (10th) stamped at 09:00 instead of 00:00: must replace, not append.
	u := market.CandleUpdate{Type: "INDEX", Symbol: "VNINDEX", Resolution: "1D", Candle: market.Candle{Time: day(10, 9), Close: 3}}
	if err := ing.Handle(context.Background(), market.Event{Kind: market.EventCandle, Candle: &u}); err != nil {
		t.Fatal(err)
	}
	s, _ := cache.GetSeries(context.Background(), "INDEX", "VNINDEX", "1D")
	if len(s.Candles) != 2 || s.Candles[1].Close != 3 || !s.Candles[1].Time.Equal(day(10, 0)) {
		t.Fatalf("candles %+v", s.Candles)
	}
	// Next day appends.
	u.Candle = market.Candle{Time: day(11, 9), Close: 4}
	_ = ing.Handle(context.Background(), market.Event{Kind: market.EventCandle, Candle: &u})
	s, _ = cache.GetSeries(context.Background(), "INDEX", "VNINDEX", "1D")
	if len(s.Candles) != 3 || len(pub.got) != 2 {
		t.Fatalf("candles %d published %d", len(s.Candles), len(pub.got))
	}
}

func TestIngestCandleWithoutHistoryStillBroadcasts(t *testing.T) {
	cache, pub := newMemCache(), &capturePub{}
	u := market.CandleUpdate{Type: "INDEX", Symbol: "VNINDEX", Resolution: "1D", Candle: market.Candle{Time: day(10, 9)}}
	if err := NewIngestor(cache, pub, time.Hour).Handle(context.Background(), market.Event{Kind: market.EventCandle, Candle: &u}); err != nil {
		t.Fatal(err)
	}
	if len(cache.ser) != 0 || len(pub.got) != 1 {
		t.Fatalf("series=%d published=%d", len(cache.ser), len(pub.got))
	}
}
