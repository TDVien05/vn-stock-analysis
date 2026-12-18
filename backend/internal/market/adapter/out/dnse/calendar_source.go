package dnse

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

// Schemas follow spec/dnse-openapi-2026-09-15.yaml: GET /market/working-dates and GET /market/trading-session.

var _ out.CalendarSource = (*Client)(nil)

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

type workingDatesResponse struct {
	WorkingDates []string `json:"workingDates"`
}

// WorkingDates implements out.CalendarSource.
func (c *Client) WorkingDates(ctx context.Context) ([]string, error) {
	raw, err := c.Get(ctx, "/market/working-dates", nil)
	if err != nil {
		return nil, err
	}
	return parseWorkingDates(raw)
}

func parseWorkingDates(raw json.RawMessage) ([]string, error) {
	var r workingDatesResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("dnse: decode working-dates: %w", err)
	}
	out := make([]string, 0, len(r.WorkingDates))
	for _, d := range r.WorkingDates {
		if dateRe.MatchString(d) { // anything else would break the string comparison used for ranges
			out = append(out, d)
		}
	}
	return out, nil
}

type tradingSessionResponse struct {
	TradingSessions []struct {
		MarketID    string `json:"marketId"`
		BoardID     string `json:"boardId"`
		ProdGroupID string `json:"tscProdGrpId"`
		SessionID   string `json:"tradingSessionId"`
		EventID     string `json:"eventId"`
		Time        string `json:"time"`
	} `json:"tradingSessions"`
}

// TradingSession implements out.CalendarSource. boardID and prodGroupID filter the answer (e.g. G1, STO).
func (c *Client) TradingSession(ctx context.Context, boardID, prodGroupID string) (market.TradingSession, error) {
	q := url.Values{}
	q.Set("boardId", boardID)
	q.Set("tscProdGrpId", prodGroupID)
	raw, err := c.Get(ctx, "/market/trading-session", q)
	if err != nil {
		return market.TradingSession{}, err
	}
	return parseTradingSession(raw, boardID, prodGroupID)
}

// parseTradingSession picks the entry for the board and product group (the filter should already
// have narrowed the list, but the answer is checked rather than trusted).
func parseTradingSession(raw json.RawMessage, boardID, prodGroupID string) (market.TradingSession, error) {
	var r tradingSessionResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return market.TradingSession{}, fmt.Errorf("dnse: decode trading-session: %w", err)
	}
	for _, s := range r.TradingSessions {
		if s.BoardID == boardID && s.ProdGroupID == prodGroupID {
			return market.TradingSession{
				MarketID: s.MarketID, BoardID: s.BoardID, ProdGroupID: s.ProdGroupID,
				SessionID: s.SessionID, EventID: s.EventID, Time: parseVNTime(s.Time),
			}, nil
		}
	}
	return market.TradingSession{}, market.ErrNoData
}
