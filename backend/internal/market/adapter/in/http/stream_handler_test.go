package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	market "stock-analysis/backend/internal/market/domain"
)

type fakeFeed struct{ ch chan market.Event }

func (f fakeFeed) Subscribe(ctx context.Context) (<-chan market.Event, error) { return f.ch, nil }

func TestEncodeEvent(t *testing.T) {
	name, data, ok := encodeEvent(market.Event{Kind: market.EventIndex, Index: &market.IndexSnapshot{Name: "VNINDEX", Value: 1.5}})
	if !ok || name != "index" || !strings.Contains(string(data), `"name":"VNINDEX"`) {
		t.Fatalf("%s %s %v", name, data, ok)
	}
	name, data, ok = encodeEvent(market.Event{Kind: market.EventCandle, Candle: &market.CandleUpdate{
		Type: "INDEX", Symbol: "VNINDEX", Resolution: "1D", Candle: market.Candle{Time: time.Unix(100, 0), Close: 2}}})
	if !ok || name != "candle" || !strings.Contains(string(data), `"time":100`) {
		t.Fatalf("%s %s %v", name, data, ok)
	}
	if _, _, ok := encodeEvent(market.Event{Kind: "x"}); ok {
		t.Fatal("unknown kind must be dropped")
	}
}

func TestStreamSendsEventsAsSSE(t *testing.T) {
	gin.SetMode(gin.TestMode)
	feed := fakeFeed{ch: make(chan market.Event, 1)}
	feed.ch <- market.Event{Kind: market.EventIndex, Index: &market.IndexSnapshot{Name: "VNINDEX"}}
	r := gin.New()
	r.GET("/s", NewMarketStreamHandler(feed).Stream)

	ctx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest(http.MethodGet, "/s", nil).WithContext(ctx)
	w := httptest.NewRecorder()
	go func() { time.Sleep(100 * time.Millisecond); cancel() }()
	r.ServeHTTP(w, req)

	body := w.Body.String()
	if ct := w.Header().Get("Content-Type"); ct != "text/event-stream" || !strings.Contains(body, "event: index\ndata: {") {
		t.Fatalf("content-type=%s body=%q", ct, body)
	}
}
