package dnse

import (
	"encoding/json"
	"testing"
)

// Board G1 quantities come in units of 10 shares; candle volumes are already shares.
func TestBoardQuantitiesBecomeShares(t *testing.T) {
	trades, stats, err := parseTrades(json.RawMessage(`{"trades":[{"symbol":"FPT","matchPrice":47.6,"matchQtty":1790,"totalVolumeTraded":827450,"time":"2026-12-11 14:45:02.888"}]}`), "FPT")
	if err != nil || trades[0].Quantity != 17900 || stats.Quantity != 17900 || stats.TotalVolume != 8274500 {
		t.Fatalf("rest trades: %+v %+v %v", trades, stats, err)
	}
	q, err := parseQuote(json.RawMessage(`{"quotes":[{"symbol":"FPT","bid":[{"price":47.55,"quantity":270}],"offer":[],"totalBidQtty":5,"totalOfferQtty":6,"time":"2026-12-11 14:45:02.888"}]}`), "FPT")
	if err != nil || q.Bids[0].Quantity != 2700 || q.TotalBid != 50 || q.TotalOffer != 60 {
		t.Fatalf("rest quote: %+v %v", q, err)
	}
	tick, ok := parseTick([]byte(`{"symbol":"FPT","matchPrice":47.6,"matchQtty":30,"totalVolumeTraded":123450}`))
	if !ok || tick.Tick.Trade.Quantity != 300 || tick.Tick.Stats.TotalVolume != 1234500 {
		t.Fatalf("stream tick: %+v", tick.Tick)
	}
	candle, ok := parseCandle([]byte(`{"time":1,"open":1,"high":1,"low":1,"close":1,"volume":1398200,"symbol":"HPG","resolution":"1D","type":"STOCK"}`))
	if !ok || candle.Candle.Candle.Volume != 1398200 {
		t.Fatalf("candles must not be converted: %+v", candle.Candle)
	}
}
