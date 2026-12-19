package dnse

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

// GET /market/corporate-actions (developers.dnse.com.vn/docs/dnse/get-corporate-actions): upcoming or
// ongoing rights events from the current ex-date on, no past events.

var _ out.CorporateSource = (*Client)(nil)

const (
	corporatePageSize = 1000
	corporateMaxPages = 5
	// corporateTimeRange is sent as in the official Python SDK sample. DNSE does not document what it
	// means, so it is not tuned.
	corporateTimeRange = "30"
	maxNameRunes       = 200
	maxDescRunes       = 1000
)

type corporateResponse struct {
	CorporateActions *[]struct { // nil = the key is missing: an error body such as {"message":"upstream error"}
		Symbol      string `json:"symbol"`
		Name        string `json:"name"`
		ExDate      string `json:"exDate"`
		RecordDate  string `json:"recordDate"`
		ProcessDate string `json:"processDate"`
		Description string `json:"description"`
	} `json:"corporateActions"`
	Pagination struct {
		TotalRecords int `json:"totalRecords"`
	} `json:"pagination"`
}

// CorporateActions implements out.CorporateSource. It reads pages until totalRecords is reached, a page
// is empty or corporateMaxPages is hit. Any failed page fails the whole call, so a partial list is never stored.
func (c *Client) CorporateActions(ctx context.Context) ([]market.CorporateAction, error) {
	var all []market.CorporateAction
	seen := 0
	for page := 1; page <= corporateMaxPages; page++ {
		q := url.Values{}
		q.Set("page", strconv.Itoa(page)) // 1-based
		q.Set("page_size", strconv.Itoa(corporatePageSize))
		q.Set("time_range", corporateTimeRange)
		raw, err := c.Get(ctx, "/market/corporate-actions", q)
		if err != nil {
			return nil, err
		}
		items, total, n, err := parseCorporate(raw)
		if err != nil {
			return nil, err
		}
		all, seen = append(all, items...), seen+n
		if n == 0 || total > 0 && seen >= total || total <= 0 && n < corporatePageSize {
			break
		}
	}
	return all, nil
}

// parseCorporate returns the usable entries, DNSE's totalRecords and how many entries the page held.
func parseCorporate(raw json.RawMessage) (items []market.CorporateAction, total, n int, err error) {
	var r corporateResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, 0, 0, fmt.Errorf("dnse: decode corporate-actions: %w", err)
	}
	if r.CorporateActions == nil {
		return nil, 0, 0, errors.New("dnse: corporate-actions answer has no corporateActions")
	}
	for _, a := range *r.CorporateActions {
		if !market.ValidSymbol(a.Symbol) || !validDate(a.ExDate) {
			continue
		}
		items = append(items, market.CorporateAction{
			Symbol: a.Symbol, ExDate: a.ExDate, RecordDate: dateOrEmpty(a.RecordDate), ProcessDate: dateOrEmpty(a.ProcessDate),
			Name: clip(a.Name, maxNameRunes), Description: clip(a.Description, maxDescRunes),
		})
	}
	return items, r.Pagination.TotalRecords, len(*r.CorporateActions), nil
}

func validDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func dateOrEmpty(s string) string {
	if validDate(s) {
		return s
	}
	return ""
}

// clip trims s and cuts it to max runes.
func clip(s string, max int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > max {
		return string(r[:max])
	}
	return s
}
