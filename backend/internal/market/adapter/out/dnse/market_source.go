package dnse

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

// Schemas below follow spec/dnse-openapi-2026-09-15.yaml in github.com/dnse-tech/openapi-sdk.

var _ out.MarketDataSource = (*Client)(nil)

// vnTime is the exchange time zone. Fixed offset so the binary needs no tzdata (Vietnam has no DST).
var vnTime = time.FixedZone("ICT", 7*3600)

type ohlcResponse struct {
	T        []int64   `json:"t"`
	O        []float64 `json:"o"`
	H        []float64 `json:"h"`
	L        []float64 `json:"l"`
	C        []float64 `json:"c"`
	V        []int64   `json:"v"`
	NextTime int64     `json:"nextTime"`
}

// OHLC implements out.MarketDataSource with GET /price/ohlc.
func (c *Client) OHLC(ctx context.Context, typ, symbol, resolution string, from, to time.Time) ([]market.Candle, error) {
	raw, err := c.GetOHLC(ctx, OHLCQuery{Type: typ, Symbol: symbol, Resolution: resolution, From: from, To: to})
	if err != nil {
		var ae *APIError
		if errors.As(err, &ae) && ae.Status == http.StatusTooManyRequests {
			err = fmt.Errorf("%w: %w", market.ErrRateLimited, err)
		}
		return nil, err
	}
	return parseOHLC(raw)
}

func parseOHLC(raw json.RawMessage) ([]market.Candle, error) {
	var r ohlcResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("dnse: decode ohlc: %w", err)
	}
	n := len(r.T)
	if len(r.O) != n || len(r.H) != n || len(r.L) != n || len(r.C) != n || len(r.V) != n {
		return nil, fmt.Errorf("dnse: ohlc arrays have different lengths")
	}
	out := make([]market.Candle, n)
	for i := range n {
		out[i] = market.Candle{Time: time.Unix(r.T[i], 0).UTC(), Open: r.O[i], High: r.H[i], Low: r.L[i], Close: r.C[i], Volume: r.V[i]}
	}
	return out, nil
}

type marketIndexResponse struct {
	MarketIndices []struct {
		MarketID         string  `json:"marketId"`
		IndexName        string  `json:"indexName"`
		TradingSessionID string  `json:"tradingSessionId"`
		TransactionTime  string  `json:"transactionTime"`
		ValueIndexes     float64 `json:"valueIndexes"`
		TotalVolume      int64   `json:"totalVolumeTraded"`
		GrossTradeAmount float64 `json:"grossTradeAmount"`
		UpperLimitCount  int     `json:"fluctuationUpperLimitIssueCount"`
		UpCount          int     `json:"fluctuationUpIssueCount"`
		SteadyCount      int     `json:"fluctuationSteadinessIssueCount"`
		DownCount        int     `json:"fluctuationDownIssueCount"`
		LowerLimitCount  int     `json:"fluctuationLowerLimitIssueCount"`
		High             float64 `json:"highestValueIndexes"`
		Low              float64 `json:"lowestValueIndexes"`
		ChangedValue     float64 `json:"changedValue"`
		ChangedRatio     float64 `json:"changedRatio"`
		PriorValue       float64 `json:"priorValueIndexes"`
	} `json:"marketIndices"`
}

// maxIndexLookbackDays bounds how far back LatestIndex looks (weekends, holidays).
const maxIndexLookbackDays = 7

// LatestIndex implements out.MarketDataSource with GET /price/{indexName}/market-index.
// DNSE requires from and to to fall on the same calendar date (Vietnam time) and has no sort
// parameter: it returns the newest entries first, so limit=1 is enough (the parser still picks the
// newest transactionTime). It walks back one calendar day at a time until it finds data.
func (c *Client) LatestIndex(ctx context.Context, name string) (market.IndexSnapshot, error) {
	now := c.now().In(vnTime)
	for i := range maxIndexLookbackDays {
		day := now.AddDate(0, 0, -i)
		from := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, vnTime)
		to := from.Add(24*time.Hour - time.Second)
		if to.After(now) {
			to = now
		}
		q := url.Values{}
		q.Set("from", strconv.FormatInt(from.Unix(), 10))
		q.Set("to", strconv.FormatInt(to.Unix(), 10))
		q.Set("limit", "1")
		raw, err := c.Get(ctx, "/price/"+url.PathEscape(name)+"/market-index", q)
		if err != nil {
			return market.IndexSnapshot{}, err
		}
		snap, ok, err := parseMarketIndex(raw)
		if err != nil {
			return market.IndexSnapshot{}, err
		}
		if ok {
			return snap, nil
		}
	}
	return market.IndexSnapshot{}, market.ErrNoData
}

func parseMarketIndex(raw json.RawMessage) (market.IndexSnapshot, bool, error) {
	var r marketIndexResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return market.IndexSnapshot{}, false, fmt.Errorf("dnse: decode market-index: %w", err)
	}
	if len(r.MarketIndices) == 0 {
		return market.IndexSnapshot{}, false, nil
	}
	// Newest entry by transactionTime; do not rely on the order DNSE returns.
	// The fixed-width "YYYY-MM-DD HH:MM:SS.fff" format also sorts lexicographically, but parse to be safe.
	best, bestT := 0, time.Time{}
	for i, e := range r.MarketIndices {
		et, _ := time.ParseInLocation("2006-01-02 15:04:05.999", e.TransactionTime, vnTime)
		if i == 0 || et.After(bestT) {
			best, bestT = i, et
		}
	}
	m := r.MarketIndices[best]
	t := bestT
	return market.IndexSnapshot{
		Name:             m.IndexName,
		MarketID:         m.MarketID,
		TradingSessionID: m.TradingSessionID,
		Value:            m.ValueIndexes,
		PriorValue:       m.PriorValue,
		Change:           m.ChangedValue,
		ChangePercent:    m.ChangedRatio,
		High:             m.High,
		Low:              m.Low,
		TotalVolume:      m.TotalVolume,
		TotalValue:       m.GrossTradeAmount,
		Advancers:        m.UpCount,
		Decliners:        m.DownCount,
		Unchanged:        m.SteadyCount,
		CeilingCount:     m.UpperLimitCount,
		FloorCount:       m.LowerLimitCount,
		Time:             t.UTC(),
	}, true, nil
}
