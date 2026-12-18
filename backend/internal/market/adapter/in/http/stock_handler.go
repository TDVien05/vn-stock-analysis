package http

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

// CodeNotTracked means the symbol is not in the worker's tracked list.
const CodeNotTracked = "not_tracked"

// StockHandler serves cached per-symbol data. Public: guests may view market data (BUSINESS.md §1).
type StockHandler struct {
	q   in.StockQuery
	log *slog.Logger
}

// NewStockHandler builds the handler.
func NewStockHandler(q in.StockQuery, log *slog.Logger) *StockHandler {
	return &StockHandler{q: q, log: log}
}

type instrumentDTO struct {
	Name            string   `json:"name"`
	ShortName       string   `json:"shortName"`
	MarketID        string   `json:"marketId"`
	SecurityGroupID string   `json:"securityGroupId"`
	ListedDate      string   `json:"listedDate"`
	Indices         []string `json:"indices"`
}

type limitsDTO struct {
	Reference float64   `json:"reference"`
	Ceiling   float64   `json:"ceiling"`
	Floor     float64   `json:"floor"`
	Status    string    `json:"status"`
	Time      time.Time `json:"time"`
}

type priceDTO struct {
	Last     float64   `json:"last"`
	Quantity int64     `json:"quantity"`
	Open     float64   `json:"open"`
	High     float64   `json:"high"`
	Low      float64   `json:"low"`
	Volume   int64     `json:"volume"`
	Value    float64   `json:"value"`
	Time     time.Time `json:"time"`
}

type levelDTO struct {
	Price    float64 `json:"price"`
	Quantity int64   `json:"quantity"`
}

type quoteDTO struct {
	Bids       []levelDTO `json:"bids"`
	Offers     []levelDTO `json:"offers"`
	TotalBid   int64      `json:"totalBid"`
	TotalOffer int64      `json:"totalOffer"`
	Time       time.Time  `json:"time"`
}

type tradeDTO struct {
	Time     time.Time `json:"time"`
	Price    float64   `json:"price"`
	Quantity int64     `json:"quantity"`
	Side     string    `json:"side"`
}

type foreignDTO struct {
	BuyVolume   int64     `json:"buyVolume"`
	SellVolume  int64     `json:"sellVolume"`
	BuyValue    int64     `json:"buyValue"`
	SellValue   int64     `json:"sellValue"`
	RoomLimit   int64     `json:"roomLimit"`
	BuyRoomLeft int64     `json:"buyRoomLeft"`
	Time        time.Time `json:"time"`
}

type stockResponse struct {
	Symbol     string         `json:"symbol"`
	Instrument *instrumentDTO `json:"instrument"`
	Limits     *limitsDTO     `json:"limits"`
	Price      *priceDTO      `json:"price"`
	Quote      *quoteDTO      `json:"quote"`
	Trades     []tradeDTO     `json:"trades"`
	Foreign    *foreignDTO    `json:"foreign"`
	// PreviousClose is null when unknown.
	PreviousClose *float64 `json:"previousClose"`
	// Pending: the symbol is listed and queued for tracking; data arrives within a minute or so.
	Pending bool `json:"pending"`
}

func priceOf(s market.TradeStats) priceDTO {
	return priceDTO{Last: s.Price, Quantity: s.Quantity, Open: s.Open, High: s.High, Low: s.Low,
		Volume: s.TotalVolume, Value: s.TotalValue, Time: s.Time}
}

func levelsOf(ls []market.Level) []levelDTO {
	out := make([]levelDTO, len(ls))
	for i, l := range ls {
		out[i] = levelDTO{Price: l.Price, Quantity: l.Quantity}
	}
	return out
}

func quoteOf(q market.Quote) quoteDTO {
	return quoteDTO{Bids: levelsOf(q.Bids), Offers: levelsOf(q.Offers), TotalBid: q.TotalBid, TotalOffer: q.TotalOffer, Time: q.Time}
}

func tradeOf(t market.Trade) tradeDTO {
	return tradeDTO{Time: t.Time, Price: t.Price, Quantity: t.Quantity, Side: t.Side}
}

func toStockResponse(v market.StockView) stockResponse {
	r := stockResponse{Symbol: v.Symbol, Pending: v.Pending, Trades: make([]tradeDTO, len(v.Trades))}
	if i := v.Instrument; i != nil {
		r.Instrument = &instrumentDTO{Name: i.Name, ShortName: i.ShortName, MarketID: i.MarketID,
			SecurityGroupID: i.SecurityGroupID, ListedDate: i.ListedDate, Indices: append([]string{}, i.Indices...)}
	}
	if v.PreviousClose > 0 {
		r.PreviousClose = &v.PreviousClose
	}
	if s := v.SecDef; s != nil {
		r.Limits = &limitsDTO{Reference: s.Reference, Ceiling: s.Ceiling, Floor: s.Floor, Status: s.Status, Time: s.Time}
	}
	if s := v.Stats; s != nil {
		p := priceOf(*s)
		r.Price = &p
	}
	if q := v.Quote; q != nil {
		d := quoteOf(*q)
		r.Quote = &d
	}
	for i, t := range v.Trades {
		r.Trades[i] = tradeOf(t)
	}
	if f := v.Foreign; f != nil {
		r.Foreign = &foreignDTO{BuyVolume: f.BuyVolume, SellVolume: f.SellVolume, BuyValue: f.BuyValue,
			SellValue: f.SellValue, RoomLimit: f.RoomLimit, BuyRoomLeft: f.BuyRoomLeft, Time: f.Time}
	}
	return r
}

// List handles GET /market/stocks: tracked symbols with whatever is cached for each.
func (h *StockHandler) List(c *gin.Context) {
	views, err := h.q.Tracked(c.Request.Context())
	if err != nil {
		h.fail(c, err)
		return
	}
	out := make([]stockResponse, len(views))
	for i, v := range views {
		out[i] = toStockResponse(v)
		out[i].Trades = []tradeDTO{} // the list view does not need the match history
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"stocks": out})
}

// Get handles GET /market/stocks/:symbol.
func (h *StockHandler) Get(c *gin.Context) {
	symbol := strings.ToUpper(c.Param("symbol"))
	if !market.ValidSymbol(symbol) {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid symbol")
		return
	}
	v, err := h.q.Stock(c.Request.Context(), symbol)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, toStockResponse(v))
}

func (h *StockHandler) fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, market.ErrNotTracked):
		httpx.AbortError(c, http.StatusNotFound, CodeNotTracked, "symbol is not tracked")
	case errors.Is(err, market.ErrNoData):
		httpx.AbortError(c, http.StatusNotFound, CodeNoData, "no data yet")
	default:
		h.log.ErrorContext(c.Request.Context(), "stock query failed", "err", err, "request_id", httpx.RequestIDOf(c))
		httpx.AbortError(c, http.StatusInternalServerError, httpx.CodeInternal, "internal error")
	}
}

func isNoData(err error) bool { return errors.Is(err, market.ErrNoData) }
