package dnse

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/out"
)

// Schemas follow spec/dnse-openapi-2026-09-15.yaml (github.com/dnse-tech/openapi-sdk). The spec does
// not state units. Prices and values are passed through; match and order-book quantities are converted
// to shares (see boardQtyUnit).

var _ out.StockSource = (*Client)(nil)

// boardRoundLot is the regular board (lô chẵn).
const boardRoundLot = "G1"

// boardQtyUnit is how many shares one unit of a G1 tick or quote quantity stands for (matchQtty,
// totalVolumeTraded, bid/offer quantity and their totals). Not stated in the DNSE docs; measured on
// 2026-12-13 on HOSE, HNX and UPCOM: grossTradeAmount / (price x totalVolumeTraded) is 10, and the
// daily OHLC volume is exactly 10 times totalVolumeTraded. OHLC, index and foreign-trading volumes are
// already in shares and must not be converted.
const boardQtyUnit = 10

func shares(qty int64) int64 { return qty * boardQtyUnit }

// parseVNTime reads DNSE's "YYYY-MM-DD HH:mm:ss.SSS" strings (GMT+7). Zero time when unparsable.
func parseVNTime(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", s, vnTime) // a fraction is accepted after the seconds
	if err != nil {
		return time.Time{}
	}
	return t.UTC()
}

func symbolPath(symbol, tail string) (string, error) {
	if !market.ValidSymbol(symbol) {
		return "", fmt.Errorf("dnse: invalid symbol")
	}
	return "/price/" + url.PathEscape(symbol) + tail, nil
}

func boardQuery() url.Values {
	q := url.Values{}
	q.Set("boardId", boardRoundLot)
	return q
}

// --- instrument: GET /market/instruments ---

type instrumentItem struct {
	Symbol          string   `json:"symbol"`
	MarketID        string   `json:"marketId"`
	SecurityGroupID string   `json:"securityGroupId"`
	ListedDate      string   `json:"listedDate"`
	ShortName       string   `json:"shortName"`
	Name            string   `json:"name"`
	IndexName       []string `json:"indexName"`
}

type instrumentsResponse struct {
	Data  []instrumentItem `json:"data"`
	Total int              `json:"total"`
}

func (d instrumentItem) toDomain() market.Instrument {
	return market.Instrument{
		Symbol: d.Symbol, MarketID: d.MarketID, SecurityGroupID: d.SecurityGroupID,
		ShortName: d.ShortName, Name: d.Name, ListedDate: d.ListedDate, Indices: d.IndexName,
	}
}

// Instrument implements out.StockSource.
func (c *Client) Instrument(ctx context.Context, symbol string) (market.Instrument, error) {
	if !market.ValidSymbol(symbol) {
		return market.Instrument{}, fmt.Errorf("dnse: invalid symbol")
	}
	q := url.Values{}
	q.Set("symbol", symbol)
	q.Set("limit", "1")
	raw, err := c.Get(ctx, "/market/instruments", q)
	if err != nil {
		return market.Instrument{}, err
	}
	return parseInstrument(raw, symbol)
}

func parseInstrument(raw json.RawMessage, symbol string) (market.Instrument, error) {
	var r instrumentsResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return market.Instrument{}, fmt.Errorf("dnse: decode instruments: %w", err)
	}
	for _, d := range r.Data {
		if d.Symbol == symbol {
			return d.toDomain(), nil
		}
	}
	return market.Instrument{}, market.ErrNoData
}

// --- secdef: GET /price/{symbol}/secdef (a JSON array) ---

type secDefItem struct {
	MarketID       string  `json:"marketId"`
	BoardID        string  `json:"boardId"`
	Symbol         string  `json:"symbol"`
	BasicPrice     float64 `json:"basicPrice"`
	CeilingPrice   float64 `json:"ceilingPrice"`
	FloorPrice     float64 `json:"floorPrice"`
	SecurityStatus string  `json:"securityStatus"`
	Time           string  `json:"time"`
}

// SecDef implements out.StockSource.
func (c *Client) SecDef(ctx context.Context, symbol string) (market.SecDef, error) {
	path, err := symbolPath(symbol, "/secdef")
	if err != nil {
		return market.SecDef{}, err
	}
	raw, err := c.Get(ctx, path, boardQuery())
	if err != nil {
		return market.SecDef{}, err
	}
	return parseSecDef(raw)
}

func parseSecDef(raw json.RawMessage) (market.SecDef, error) {
	var items []secDefItem
	if err := json.Unmarshal(raw, &items); err != nil {
		return market.SecDef{}, fmt.Errorf("dnse: decode secdef: %w", err)
	}
	if len(items) == 0 {
		return market.SecDef{}, market.ErrNoData
	}
	d := items[0]
	return market.SecDef{
		Symbol: d.Symbol, MarketID: d.MarketID, BoardID: d.BoardID,
		Reference: d.BasicPrice, Ceiling: d.CeilingPrice, Floor: d.FloorPrice,
		Status: d.SecurityStatus, Time: parseVNTime(d.Time),
	}, nil
}

// --- trades: GET /price/{symbol}/trades/latest ---

type tradeItem struct {
	Symbol            string  `json:"symbol"`
	MatchPrice        float64 `json:"matchPrice"`
	MatchQtty         int64   `json:"matchQtty"`
	Side              string  `json:"side"`
	TotalVolumeTraded int64   `json:"totalVolumeTraded"`
	GrossTradeAmount  float64 `json:"grossTradeAmount"`
	HighestPrice      float64 `json:"highestPrice"`
	LowestPrice       float64 `json:"lowestPrice"`
	OpenPrice         float64 `json:"openPrice"`
	Time              string  `json:"time"`
}

// LatestTrades implements out.StockSource.
func (c *Client) LatestTrades(ctx context.Context, symbol string) ([]market.Trade, market.TradeStats, error) {
	path, err := symbolPath(symbol, "/trades/latest")
	if err != nil {
		return nil, market.TradeStats{}, err
	}
	raw, err := c.Get(ctx, path, boardQuery())
	if err != nil {
		return nil, market.TradeStats{}, err
	}
	return parseTrades(raw, symbol)
}

func parseTrades(raw json.RawMessage, symbol string) ([]market.Trade, market.TradeStats, error) {
	var r struct {
		Trades []tradeItem `json:"trades"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, market.TradeStats{}, fmt.Errorf("dnse: decode trades: %w", err)
	}
	if len(r.Trades) == 0 {
		return nil, market.TradeStats{}, market.ErrNoData
	}
	type timed struct {
		t market.Trade
		i tradeItem
	}
	list := make([]timed, len(r.Trades))
	for k, it := range r.Trades {
		side := it.Side
		if side == "UNSPECIFIED" {
			side = ""
		}
		list[k] = timed{t: market.Trade{Time: parseVNTime(it.Time), Price: it.MatchPrice, Quantity: shares(it.MatchQtty), Side: side}, i: it}
	}
	// The order is not documented: sort newest first so callers can rely on it.
	sort.SliceStable(list, func(a, b int) bool { return list[a].t.Time.After(list[b].t.Time) })
	trades := make([]market.Trade, len(list))
	for k := range list {
		trades[k] = list[k].t
	}
	n := list[0].i
	stats := market.TradeStats{
		Symbol: symbol, Price: n.MatchPrice, Quantity: shares(n.MatchQtty), TotalVolume: shares(n.TotalVolumeTraded),
		TotalValue: n.GrossTradeAmount, Open: n.OpenPrice, High: n.HighestPrice, Low: n.LowestPrice,
		Time: list[0].t.Time,
	}
	return trades, stats, nil
}

// --- quotes: GET /price/{symbol}/quotes/latest ---

type levelItem struct {
	Price    float64 `json:"price"`
	Quantity int64   `json:"quantity"`
}

type quoteItem struct {
	Symbol     string      `json:"symbol"`
	Bid        []levelItem `json:"bid"`
	Offer      []levelItem `json:"offer"`
	TotalOffer int64       `json:"totalOfferQtty"`
	TotalBid   int64       `json:"totalBidQtty"`
	Time       string      `json:"time"`
}

func levels(in []levelItem) []market.Level {
	out := make([]market.Level, len(in))
	for i, l := range in {
		out[i] = market.Level{Price: l.Price, Quantity: shares(l.Quantity)}
	}
	return out
}

// LatestQuote implements out.StockSource.
func (c *Client) LatestQuote(ctx context.Context, symbol string) (market.Quote, error) {
	path, err := symbolPath(symbol, "/quotes/latest")
	if err != nil {
		return market.Quote{}, err
	}
	raw, err := c.Get(ctx, path, boardQuery())
	if err != nil {
		return market.Quote{}, err
	}
	return parseQuote(raw, symbol)
}

func parseQuote(raw json.RawMessage, symbol string) (market.Quote, error) {
	var r struct {
		Quotes []quoteItem `json:"quotes"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return market.Quote{}, fmt.Errorf("dnse: decode quotes: %w", err)
	}
	if len(r.Quotes) == 0 {
		return market.Quote{}, market.ErrNoData
	}
	best, bestT := r.Quotes[0], parseVNTime(r.Quotes[0].Time)
	for _, q := range r.Quotes[1:] {
		if t := parseVNTime(q.Time); t.After(bestT) {
			best, bestT = q, t
		}
	}
	return market.Quote{
		Symbol: symbol, Bids: levels(best.Bid), Offers: levels(best.Offer),
		TotalBid: shares(best.TotalBid), TotalOffer: shares(best.TotalOffer), Time: bestT,
	}, nil
}

// --- foreign: GET /price/{symbol}/foreign-trading ---

type foreignItem struct {
	TotalSellVolume       int64  `json:"totalSellVolume"`
	TotalSellTradedAmount int64  `json:"totalSellTradedAmount"`
	TotalBuyVolume        int64  `json:"totalBuyVolume"`
	TotalBuyTradedAmount  int64  `json:"totalBuyTradedAmount"`
	OrderLimitQuantity    int64  `json:"foreignerOrderLimitQuantity"`
	BuyPossibleQuantity   int64  `json:"foreignerBuyPossibleQuantity"`
	Time                  string `json:"time"`
}

// LatestForeign implements out.StockSource. The endpoint takes at most one day per request, so it
// asks for the newest record of the last 24 hours.
func (c *Client) LatestForeign(ctx context.Context, symbol string) (market.Foreign, error) {
	path, err := symbolPath(symbol, "/foreign-trading")
	if err != nil {
		return market.Foreign{}, err
	}
	to := c.now()
	q := boardQuery()
	q.Set("from", strconv.FormatInt(to.Add(-24*time.Hour).Add(time.Second).Unix(), 10))
	q.Set("to", strconv.FormatInt(to.Unix(), 10))
	q.Set("limit", "1")
	q.Set("order", "DESC")
	raw, err := c.Get(ctx, path, q)
	if err != nil {
		return market.Foreign{}, err
	}
	return parseForeign(raw, symbol)
}

func parseForeign(raw json.RawMessage, symbol string) (market.Foreign, error) {
	var r struct {
		Foreigners []foreignItem `json:"foreigners"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return market.Foreign{}, fmt.Errorf("dnse: decode foreign-trading: %w", err)
	}
	if len(r.Foreigners) == 0 {
		return market.Foreign{}, market.ErrNoData
	}
	best, bestT := r.Foreigners[0], parseVNTime(r.Foreigners[0].Time)
	for _, f := range r.Foreigners[1:] {
		if t := parseVNTime(f.Time); t.After(bestT) {
			best, bestT = f, t
		}
	}
	return market.Foreign{
		Symbol: symbol, BuyVolume: best.TotalBuyVolume, SellVolume: best.TotalSellVolume,
		BuyValue: best.TotalBuyTradedAmount, SellValue: best.TotalSellTradedAmount,
		RoomLimit: best.OrderLimitQuantity, BuyRoomLeft: best.BuyPossibleQuantity, Time: bestT,
	}, nil
}

// --- listing: GET /market/instruments with filters and paging ---

// ListInstruments implements out.StockSource.
func (c *Client) ListInstruments(ctx context.Context, marketID, groupID string, page, limit int) ([]market.Instrument, int, error) {
	q := url.Values{}
	if marketID != "" {
		q.Set("marketId", marketID)
	}
	if groupID != "" {
		q.Set("securityGroupId", groupID)
	}
	q.Set("limit", strconv.Itoa(limit))
	q.Set("page", strconv.Itoa(page))
	raw, err := c.Get(ctx, "/market/instruments", q)
	if err != nil {
		return nil, 0, err
	}
	return parseInstrumentList(raw)
}

func parseInstrumentList(raw json.RawMessage) ([]market.Instrument, int, error) {
	var r instrumentsResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, 0, fmt.Errorf("dnse: decode instruments: %w", err)
	}
	out := make([]market.Instrument, 0, len(r.Data))
	for _, d := range r.Data {
		if d.Symbol != "" {
			out = append(out, d.toDomain())
		}
	}
	return out, r.Total, nil
}
