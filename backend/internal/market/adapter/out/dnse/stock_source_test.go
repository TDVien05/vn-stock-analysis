package dnse

import (
	"errors"
	"testing"
	"time"

	market "stock-analysis/backend/internal/market/domain"
)

func TestParseInstrument(t *testing.T) {
	raw := `{"data":[{"symbol":"ACB","marketId":"STO","securityGroupId":"ST","symbolType":"","listedDate":"2020-12-09","shortName":"Ngân hàng Á Châu","name":"Ngân hàng TMCP Á Châu","indexName":["VN100","VN30"]}],"total":1,"page":1,"pageSize":1}`
	got, err := parseInstrument([]byte(raw), "ACB")
	if err != nil || got.ShortName != "Ngân hàng Á Châu" || got.MarketID != "STO" || len(got.Indices) != 2 {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := parseInstrument([]byte(raw), "FPT"); !errors.Is(err, market.ErrNoData) {
		t.Fatalf("other symbol must be ErrNoData, got %v", err)
	}
}

func TestParseSecDef(t *testing.T) {
	raw := `[{"marketId":"STO","boardId":"G1","isin":"VN000000HPG4","symbol":"HPG","productGrpId":"STO","securityGroupId":"ST","basicPrice":94.1,"ceilingPrice":100.6,"floorPrice":87.6,"securityStatus":"NO_HALT","listingDate":"2007-11-15T00:00:00Z","finalTradeDate":null,"time":"2026-08-04 08:00:24.008"}]`
	got, err := parseSecDef([]byte(raw))
	if err != nil || got.Reference != 94.1 || got.Ceiling != 100.6 || got.Floor != 87.6 || got.Status != "NO_HALT" {
		t.Fatalf("%+v %v", got, err)
	}
	want := time.Date(2026, 8, 4, 8, 0, 24, 0, time.FixedZone("", 7*3600)).UTC()
	if !got.Time.Truncate(time.Second).Equal(want) {
		t.Fatalf("time %v want %v", got.Time, want)
	}
	if _, err := parseSecDef([]byte(`[]`)); !errors.Is(err, market.ErrNoData) {
		t.Fatal("empty array must be ErrNoData")
	}
}

func TestParseTradesSortsNewestFirstAndBuildsStats(t *testing.T) {
	raw := `{"trades":[
	 {"symbol":"ACB","matchPrice":23.3,"matchQtty":10,"side":"BUY","totalVolumeTraded":427960,"grossTradeAmount":100.0,"highestPrice":23.55,"lowestPrice":23.3,"openPrice":23.5,"time":"2026-05-27 09:43:31.100"},
	 {"symbol":"ACB","matchPrice":23.35,"matchQtty":20,"side":"UNSPECIFIED","totalVolumeTraded":427980,"grossTradeAmount":100.295515,"highestPrice":23.55,"lowestPrice":23.3,"openPrice":23.5,"time":"2026-05-27 09:43:32.706"}]}`
	trades, stats, err := parseTrades([]byte(raw), "ACB")
	if err != nil || len(trades) != 2 {
		t.Fatalf("%v %v", trades, err)
	}
	if trades[0].Price != 23.35 || trades[0].Side != "" || trades[1].Side != "BUY" {
		t.Fatalf("order/side wrong: %+v", trades)
	}
	if stats.Price != 23.35 || stats.TotalVolume != 4279800 || stats.Open != 23.5 || stats.High != 23.55 || stats.Low != 23.3 {
		t.Fatalf("stats %+v", stats)
	}
	if _, _, err := parseTrades([]byte(`{"trades":[]}`), "ACB"); !errors.Is(err, market.ErrNoData) {
		t.Fatal("empty must be ErrNoData")
	}
}

func TestParseQuotePicksNewest(t *testing.T) {
	raw := `{"quotes":[{"symbol":"ACB","bid":[{"price":24.55,"quantity":60590},{"price":24.5,"quantity":30250}],"offer":[{"price":24.6,"quantity":10450}],"totalOfferQtty":0,"totalBidQtty":0,"time":"2026-05-27 09:49:01.001"},
	{"symbol":"ACB","bid":[{"price":24.4,"quantity":1}],"offer":[],"totalOfferQtty":5,"totalBidQtty":6,"time":"2026-05-27 09:40:00.000"}]}`
	q, err := parseQuote([]byte(raw), "ACB")
	if err != nil || len(q.Bids) != 2 || q.Bids[0].Price != 24.55 || len(q.Offers) != 1 || q.Offers[0].Quantity != 104500 {
		t.Fatalf("%+v %v", q, err)
	}
}

func TestParseForeign(t *testing.T) {
	raw := `{"foreigners":[{"marketId":"STO","boardId":"G1","symbol":"ACB","tradingSessionId":"40","sellVolume":200,"sellTradedAmount":19800000,"buyVolume":500,"buyTradedAmount":49350000,"totalSellVolume":200,"totalSellTradedAmount":19800000,"totalBuyVolume":500,"totalBuyTradedAmount":49350000,"foreignerOrderLimitQuantity":62397864,"foreignerBuyPossibleQuantity":265119351,"time":"2026-08-03 11:30:00.091"}],"nextPageToken":null}`
	f, err := parseForeign([]byte(raw), "ACB")
	if err != nil || f.BuyVolume != 500 || f.SellVolume != 200 || f.BuyValue != 49350000 || f.RoomLimit != 62397864 || f.BuyRoomLeft != 265119351 {
		t.Fatalf("%+v %v", f, err)
	}
}

func TestSymbolPathRejectsBadSymbols(t *testing.T) {
	if _, err := symbolPath("HPG/../x", "/secdef"); err == nil {
		t.Fatal("must reject")
	}
	if p, err := symbolPath("HPG", "/secdef"); err != nil || p != "/price/HPG/secdef" {
		t.Fatalf("%s %v", p, err)
	}
}

func TestParseInstrumentList(t *testing.T) {
	raw := `{"data":[{"symbol":"ACB","marketId":"STO","securityGroupId":"ST","shortName":"ACB","name":"Ngân hàng TMCP Á Châu","indexName":["VN30"]},{"symbol":"","marketId":"STO"},{"symbol":"E1VFVN30","marketId":"STO","securityGroupId":"EF","indexName":[]}],"total":2,"page":1,"pageSize":3}`
	items, total, err := parseInstrumentList([]byte(raw))
	if err != nil || len(items) != 2 || total != 2 || items[1].SecurityGroupID != "EF" || items[0].Indices[0] != "VN30" {
		t.Fatalf("%+v total=%d err=%v", items, total, err)
	}
}
