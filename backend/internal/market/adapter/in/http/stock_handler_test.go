package http

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	market "stock-analysis/backend/internal/market/domain"
)

type fakeStocks struct {
	view market.StockView
	err  error
}

func (f fakeStocks) Tracked(context.Context) ([]market.StockView, error) {
	return []market.StockView{f.view}, f.err
}
func (f fakeStocks) Stock(context.Context, string) (market.StockView, error) { return f.view, f.err }

func stockRouter(f fakeStocks) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	h := NewStockHandler(f, slog.Default())
	r.GET("/stocks", h.List)
	r.GET("/stocks/:symbol", h.Get)
	return r
}

func TestStockGetReturnsAllParts(t *testing.T) {
	now := time.Now()
	v := market.StockView{Symbol: "HPG",
		Instrument: &market.Instrument{ShortName: "Hoa Phat", Indices: []string{"VN30"}},
		SecDef:     &market.SecDef{Reference: 26, Ceiling: 27.8, Floor: 24.2},
		Stats:      &market.TradeStats{Symbol: "HPG", Price: 26.8, TotalVolume: 10, Time: now},
		Quote:      &market.Quote{Bids: []market.Level{{Price: 26.75, Quantity: 5}}},
		Trades:     []market.Trade{{Time: now, Price: 26.8, Quantity: 3, Side: "BUY"}},
		Foreign:    &market.Foreign{BuyVolume: 7},
	}
	w := httptest.NewRecorder()
	stockRouter(fakeStocks{view: v}).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/stocks/hpg", nil))
	if w.Code != 200 {
		t.Fatalf("status %d body %s", w.Code, w.Body)
	}
	var got map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"instrument", "limits", "price", "quote", "foreign"} {
		if got[k] == nil {
			t.Fatalf("%s missing: %s", k, w.Body)
		}
	}
	if got["symbol"] != "HPG" || len(got["trades"].([]any)) != 1 {
		t.Fatalf("%s", w.Body)
	}
}

func TestStockGetErrors(t *testing.T) {
	cases := []struct {
		err    error
		path   string
		status int
		code   string
	}{
		{market.ErrNotTracked, "/stocks/VCB", 404, "not_tracked"},
		{market.ErrNoData, "/stocks/HPG", 404, "no_data"},
		{nil, "/stocks/H%20G", 400, "validation_error"},
	}
	for _, c := range cases {
		w := httptest.NewRecorder()
		stockRouter(fakeStocks{err: c.err}).ServeHTTP(w, httptest.NewRequest(http.MethodGet, c.path, nil))
		if w.Code != c.status || !strings.Contains(w.Body.String(), c.code) {
			t.Fatalf("%s: %d %s", c.path, w.Code, w.Body)
		}
	}
}

func TestEncodeStockEvents(t *testing.T) {
	name, data, ok := encodeEvent(market.Event{Kind: market.EventTrade, Tick: &market.Tick{
		Stats: market.TradeStats{Symbol: "HPG", Price: 26.8}, Trade: market.Trade{Price: 26.8, Quantity: 5}}})
	if !ok || name != "trade" || !strings.Contains(string(data), `"symbol":"HPG"`) || !strings.Contains(string(data), `"last":26.8`) {
		t.Fatalf("%s %s %v", name, data, ok)
	}
	name, data, ok = encodeEvent(market.Event{Kind: market.EventQuote, Quote: &market.Quote{Symbol: "HPG",
		Bids: []market.Level{{Price: 1, Quantity: 2}}}})
	if !ok || name != "quote" || !strings.Contains(string(data), `"bids":[{"price":1,"quantity":2}]`) {
		t.Fatalf("%s %s %v", name, data, ok)
	}
}

func TestStockListOmitsTradeHistory(t *testing.T) {
	v := market.StockView{Symbol: "HPG", Trades: []market.Trade{{Price: 1}}, Stats: &market.TradeStats{Price: 1}}
	w := httptest.NewRecorder()
	stockRouter(fakeStocks{view: v}).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/stocks", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"trades":[]`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}
