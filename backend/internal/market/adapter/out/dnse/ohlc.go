package dnse

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"
)

// OHLCQuery is GET /price/ohlc. Type is STOCK, DERIVATIVE or INDEX. Resolution: 1, 3, 5, 15, 30, 1H, 1D, 1W.
type OHLCQuery struct {
	Type       string
	Symbol     string
	Resolution string
	From, To   time.Time
}

// GetOHLC returns the raw response: its schema was not published in the pages we could read, so
// parsing into candles is deferred until a real sandbox/production response is captured.
func (c *Client) GetOHLC(ctx context.Context, q OHLCQuery) (json.RawMessage, error) {
	if q.Type == "" || q.Symbol == "" || q.Resolution == "" || !q.To.After(q.From) {
		return nil, fmt.Errorf("dnse: ohlc needs type, symbol, resolution and from < to")
	}
	v := url.Values{}
	v.Set("type", q.Type)
	v.Set("symbol", q.Symbol)
	v.Set("resolution", q.Resolution)
	v.Set("from", strconv.FormatInt(q.From.Unix(), 10)) // Unix seconds (from the SDK example)
	v.Set("to", strconv.FormatInt(q.To.Unix(), 10))
	return c.Get(ctx, "/price/ohlc", v)
}
