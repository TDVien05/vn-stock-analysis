package dnse

import (
	"io"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	market "stock-analysis/backend/internal/market/domain"
)

func TestParseMarketIndexFromDocsSample(t *testing.T) {
	raw := `{"indexName":"VNINDEX","changedRatio":0.41,"changedValue":6.84,"fluctuationSteadinessIssueCount":67,"fluctuationDownIssueCount":158,"fluctuationUpIssueCount":144,"fluctuationLowerLimitIssueCount":null,"fluctuationUpperLimitIssueCount":7,"lowestValueIndexes":1662.05,"highestValueIndexes":1677.83,"priorValueIndexes":1662.54,"valueIndexes":1669.38,"grossTradeAmount":18650.46734291,"totalVolumeTraded":706563754,"marketIndexClass":"HSX","marketId":"STO","tradingSessionId":"40","transactTime":{"Seconds":1774940705,"Nanos":0}}`
	ev, ok := parseStreamMessage([]byte(raw))
	if !ok || ev.Kind != market.EventIndex {
		t.Fatalf("not parsed: %+v", ev)
	}
	s := ev.Index
	if s.Name != "VNINDEX" || s.Value != 1669.38 || s.Advancers != 144 || s.Decliners != 158 || s.Unchanged != 67 ||
		s.CeilingCount != 7 || s.FloorCount != 0 || s.TotalVolume != 706563754 || s.ChangePercent != 0.41 ||
		!s.Time.Equal(time.Unix(1774940705, 0).UTC()) {
		t.Fatalf("wrong snapshot: %+v", s)
	}
}

func TestParseIndexOHLCFromDocsSample(t *testing.T) {
	raw := `{"time":1757988000,"open":1696.87,"high":1696.87,"low":1686.02,"close":1686.31,"volume":435873728,"symbol":"VNINDEX","resolution":"1D","lastUpdated":1757993070,"type":"INDEX"}`
	ev, ok := parseStreamMessage([]byte(raw))
	if !ok || ev.Kind != market.EventCandle || ev.Candle.Symbol != "VNINDEX" || ev.Candle.Resolution != "1D" ||
		ev.Candle.Candle.Close != 1686.31 || ev.Candle.Candle.Volume != 435873728 {
		t.Fatalf("bad candle: %+v", ev)
	}
}

func TestParseIgnoresOtherMessages(t *testing.T) {
	for _, raw := range []string{
		`{"action":"subscribed"}`,
		`not json`,
		`{"time":1,"open":1,"high":1,"low":1,"close":1,"volume":"12","symbol":"VN30F1M","resolution":"1","type":"DERIVATIVE"}`,
		`{"symbol":"HPG","note":"nothing we know"}`,
	} {
		if _, ok := parseStreamMessage([]byte(raw)); ok {
			t.Fatalf("should ignore %s", raw)
		}
	}
}

func TestSubscribeMessage(t *testing.T) {
	m := subscribeMessage(market.StreamSpec{Indices: []string{"VNINDEX", "VN30"}, CandleResolution: "1D"})
	chans := m["channels"].([]channelSub)
	if m["action"] != "subscribe" || len(chans) != 3 ||
		chans[0].Name != "market_index.VNINDEX.json" || chans[1].Name != "market_index.VN30.json" ||
		chans[2].Name != "ohlc.1D.json" || len(chans[2].Symbols) != 2 {
		t.Fatalf("bad subscribe: %+v", m)
	}
}

func TestAuthMessageSignsKeyTimestampNonce(t *testing.T) {
	s := &Streamer{cfg: Config{APIKey: "k", APISecret: "s"}, log: slog.New(slog.NewTextHandler(io.Discard, nil)),
		now: func() time.Time { return time.Unix(1700000000, 123000) }}
	m := s.authMessage()
	if m["action"] != "auth" || m["api_key"] != "k" || m["timestamp"] != int64(1700000000) {
		t.Fatalf("bad auth: %+v", m)
	}
	nonce := m["nonce"].(string)
	if _, err := strconv.ParseInt(nonce, 10, 64); err != nil || len(nonce) < 15 {
		t.Fatalf("nonce must be microseconds: %s", nonce)
	}
	if sig := m["signature"].(string); len(sig) != 64 || strings.ToLower(sig) != sig {
		t.Fatalf("signature must be 64 hex chars: %s", sig)
	}
}

func TestStreamerRejectsProxyAndNeedsCredentials(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := NewStreamer(Config{Env: "production", RatePerSecond: 1, APIKey: "k", APISecret: "s", ProxyURL: "http://p:1"}, log); err == nil {
		t.Fatal("proxy must be rejected for streaming")
	}
	if _, err := NewStreamer(Config{Env: "production", RatePerSecond: 1}, log); err == nil {
		t.Fatal("credentials required")
	}
}

func TestBackoffGrowsAndIsBounded(t *testing.T) {
	for a := range 20 {
		if d := backoffFor(a); d <= 0 || d > maxBackoff {
			t.Fatalf("attempt %d: %v", a, d)
		}
	}
}

func TestParseTickAndQuote(t *testing.T) {
	tick := `{"marketId":"STO","boardId":"G1","isin":"VN000000HPG4","symbol":"HPG","matchPrice":26.8,"matchQtty":300,"totalVolumeTraded":1234500,"grossTradeAmount":33000.5,"highestPrice":27,"lowestPrice":26.5,"openPrice":26.6,"tradingSessionId":"40","time":{"Seconds":1774940705,"Nanos":5000000}}`
	ev, ok := parseStreamMessage([]byte(tick))
	if !ok || ev.Kind != market.EventTrade || ev.Tick.Stats.Symbol != "HPG" || ev.Tick.Stats.Price != 26.8 ||
		ev.Tick.Trade.Quantity != 3000 || ev.Tick.Stats.TotalVolume != 12345000 || ev.Tick.Stats.Open != 26.6 {
		t.Fatalf("tick: %+v ok=%v", ev, ok)
	}
	quote := `{"symbol":"HPG","bid":[{"price":26.75,"quantity":1000},{"price":26.7,"quantity":500}],"offer":[{"price":26.8,"quantity":200}],"totalOfferQtty":9000,"totalBidQtty":8000,"time":{"Seconds":1774940705,"Nanos":0}}`
	ev, ok = parseStreamMessage([]byte(quote))
	if !ok || ev.Kind != market.EventQuote || len(ev.Quote.Bids) != 2 || ev.Quote.Offers[0].Price != 26.8 || ev.Quote.TotalBid != 80000 {
		t.Fatalf("quote: %+v ok=%v", ev, ok)
	}
}

func TestStockCandleAccepted(t *testing.T) {
	raw := `{"time":1757992500,"open":30.4,"high":30.4,"low":30.25,"close":30.3,"volume":1398200,"symbol":"HPG","resolution":"1D","lastUpdated":1757993014,"type":"STOCK"}`
	if ev, ok := parseStreamMessage([]byte(raw)); !ok || ev.Candle.Type != "STOCK" || ev.Candle.Symbol != "HPG" {
		t.Fatalf("stock candle: %+v ok=%v", ev, ok)
	}
}

func TestSubscribeIncludesTrackedSymbols(t *testing.T) {
	m := subscribeMessage(market.StreamSpec{Indices: []string{"VNINDEX"}, Symbols: []string{"FPT", "HPG"}, CandleResolution: "1D"})
	chans := m["channels"].([]channelSub)
	names := map[string][]string{}
	for _, c := range chans {
		names[c.Name] = c.Symbols
	}
	if len(names["tick.G1.json"]) != 2 || len(names["top_price.G1.json"]) != 2 || len(names["ohlc.1D.json"]) != 3 {
		t.Fatalf("channels: %+v", names)
	}
}

func chanMap(t *testing.T, m map[string]any) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for _, c := range m["channels"].([]channelSub) {
		out[c.Name] = c.Symbols
	}
	return out
}

func TestDiffMessagesUnsubscribesRemovedAndResubscribesFullList(t *testing.T) {
	spec := market.StreamSpec{Indices: []string{"VNINDEX"}, CandleResolution: "1D"}
	msgs := diffMessages(spec, []string{"FPT", "HPG"}, []string{"HPG", "VCB"})
	if len(msgs) != 2 || msgs[0]["action"] != "unsubscribe" || msgs[1]["action"] != "subscribe" {
		t.Fatalf("unexpected messages: %v", msgs)
	}
	un := chanMap(t, msgs[0])
	if len(un) != 3 || un["tick.G1.json"][0] != "FPT" || len(un["tick.G1.json"]) != 1 {
		t.Fatalf("unsubscribe tick: %v", un)
	}
	if got := un["ohlc.1D.json"]; len(got) != 1 || got[0] != "FPT" { // VNINDEX must stay subscribed
		t.Fatalf("unsubscribe ohlc must not drop the index: %v", got)
	}
	if _, ok := un["market_index.VNINDEX.json"]; ok {
		t.Fatal("index channel must not be unsubscribed")
	}
	sub := chanMap(t, msgs[1])
	if got := sub["tick.G1.json"]; len(got) != 2 || got[0] != "HPG" || got[1] != "VCB" {
		t.Fatalf("subscribe carries the full list: %v", got)
	}
}

func TestDiffMessagesNoChangeAndOnlyRemoval(t *testing.T) {
	spec := market.StreamSpec{CandleResolution: "1D"}
	if m := diffMessages(spec, []string{"A"}, []string{"A"}); len(m) != 0 {
		t.Fatalf("no change must send nothing: %v", m)
	}
	m := diffMessages(spec, []string{"A", "B"}, []string{"A"})
	if len(m) != 1 || m[0]["action"] != "unsubscribe" {
		t.Fatalf("%v", m)
	}
	m = diffMessages(spec, nil, []string{"A"})
	if len(m) != 1 || m[0]["action"] != "subscribe" {
		t.Fatalf("%v", m)
	}
}

func TestSetSymbolsBeforeRunIsKept(t *testing.T) {
	s := &Streamer{changed: make(chan struct{}, 1)}
	s.SetSymbols([]string{"FPT"})
	s.SetSymbols([]string{"FPT"}) // same list: no extra wake-up
	if len(s.changed) != 1 || !slices.Equal(s.currentSymbols(), []string{"FPT"}) {
		t.Fatalf("changed=%d symbols=%v", len(s.changed), s.currentSymbols())
	}
}
