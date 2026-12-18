package http

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

const (
	maxStreamClients = 1000
	keepAliveEvery   = 20 * time.Second
	// Fallback when the server cannot extend the write deadline: end the stream before the server
	// WriteTimeout (30s) does; EventSource reconnects by itself.
	fallbackLifetime = 25 * time.Second
)

// MarketStreamHandler serves realtime market updates as Server-Sent Events. Public, read-only.
type MarketStreamHandler struct {
	feed    in.MarketFeed
	clients atomic.Int64
}

// NewMarketStreamHandler builds the handler.
func NewMarketStreamHandler(feed in.MarketFeed) *MarketStreamHandler {
	return &MarketStreamHandler{feed: feed}
}

type candleEvent struct {
	Type       string         `json:"type"`
	Symbol     string         `json:"symbol"`
	Resolution string         `json:"resolution"`
	Candle     candleResponse `json:"candle"`
}

type tradeEvent struct {
	Symbol string   `json:"symbol"`
	Price  priceDTO `json:"price"`
	Trade  tradeDTO `json:"trade"`
}

type quoteEvent struct {
	Symbol string   `json:"symbol"`
	Quote  quoteDTO `json:"quote"`
}

// Stream handles GET /market/stream. Events: "index" (same JSON as GET /market/indices/:name) and
// "candle" ({type, symbol, resolution, candle}), "trade" ({symbol, price, trade}) and "quote" ({symbol, quote}).
func (h *MarketStreamHandler) Stream(c *gin.Context) {
	if h.clients.Add(1) > maxStreamClients {
		h.clients.Add(-1)
		httpx.AbortError(c, http.StatusServiceUnavailable, httpx.CodeInternal, "too many live connections")
		return
	}
	defer h.clients.Add(-1)

	ctx := c.Request.Context()
	events, err := h.feed.Subscribe(ctx)
	if err != nil {
		httpx.AbortError(c, http.StatusInternalServerError, httpx.CodeInternal, "internal error")
		return
	}

	hd := c.Writer.Header()
	hd.Set("Content-Type", "text/event-stream")
	hd.Set("Cache-Control", "no-cache, no-transform")
	hd.Set("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	rc := http.NewResponseController(c.Writer)
	var deadline <-chan time.Time
	if rc.SetWriteDeadline(time.Time{}) != nil { // cannot lift the server WriteTimeout
		deadline = time.After(fallbackLifetime)
	}
	write := func(s string) error {
		_ = rc.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if _, err := io.WriteString(c.Writer, s); err != nil {
			return err
		}
		c.Writer.Flush()
		return nil
	}
	if write("retry: 3000\n\n") != nil {
		return
	}
	ka := time.NewTicker(keepAliveEvery)
	defer ka.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-deadline:
			return
		case <-ka.C:
			if write(": keep-alive\n\n") != nil {
				return
			}
		case e, ok := <-events:
			if !ok {
				return
			}
			name, data, ok := encodeEvent(e)
			if !ok {
				continue
			}
			if write(fmt.Sprintf("event: %s\ndata: %s\n\n", name, data)) != nil {
				return
			}
		}
	}
}

func encodeEvent(e market.Event) (string, []byte, bool) {
	var v any
	switch {
	case e.Kind == market.EventIndex && e.Index != nil:
		s := e.Index
		v = indexResponse{
			Name: s.Name, Value: s.Value, PriorValue: s.PriorValue, Change: s.Change, ChangePercent: s.ChangePercent,
			High: s.High, Low: s.Low, TotalVolume: s.TotalVolume, TotalValue: s.TotalValue,
			Advancers: s.Advancers, Decliners: s.Decliners, Unchanged: s.Unchanged,
			CeilingCount: s.CeilingCount, FloorCount: s.FloorCount, Time: s.Time, FetchedAt: s.FetchedAt,
		}
	case e.Kind == market.EventCandle && e.Candle != nil:
		u, k := e.Candle, e.Candle.Candle
		v = candleEvent{Type: u.Type, Symbol: u.Symbol, Resolution: u.Resolution,
			Candle: candleResponse{Time: k.Time.Unix(), Open: k.Open, High: k.High, Low: k.Low, Close: k.Close, Volume: k.Volume}}
	case e.Kind == market.EventTrade && e.Tick != nil:
		p := priceOf(e.Tick.Stats)
		v = tradeEvent{Symbol: e.Tick.Stats.Symbol, Price: p, Trade: tradeOf(e.Tick.Trade)}
	case e.Kind == market.EventQuote && e.Quote != nil:
		v = quoteEvent{Symbol: e.Quote.Symbol, Quote: quoteOf(*e.Quote)}
	default:
		return "", nil, false
	}
	b, err := json.Marshal(v)
	return e.Kind, b, err == nil
}
