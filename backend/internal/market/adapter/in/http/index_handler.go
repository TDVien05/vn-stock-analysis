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

// CodeNoData means the worker has not cached this data yet.
const CodeNoData = "no_data"

// MarketHandler serves cached market data. Public: guests may view market data (BUSINESS.md §1).
type MarketHandler struct {
	q   in.MarketQuery
	log *slog.Logger
}

// NewMarketHandler builds the handler.
func NewMarketHandler(q in.MarketQuery, log *slog.Logger) *MarketHandler {
	return &MarketHandler{q: q, log: log}
}

type indexResponse struct {
	Name          string    `json:"name"`
	Value         float64   `json:"value"`
	PriorValue    float64   `json:"priorValue"`
	Change        float64   `json:"change"`
	ChangePercent float64   `json:"changePercent"`
	High          float64   `json:"high"`
	Low           float64   `json:"low"`
	TotalVolume   int64     `json:"totalVolume"`
	TotalValue    float64   `json:"totalValue"`
	Advancers     int       `json:"advancers"`
	Decliners     int       `json:"decliners"`
	Unchanged     int       `json:"unchanged"`
	CeilingCount  int       `json:"ceilingCount"`
	FloorCount    int       `json:"floorCount"`
	Time          time.Time `json:"time"`
	FetchedAt     time.Time `json:"fetchedAt"`
}

type candleResponse struct {
	Time   int64   `json:"time"` // Unix seconds
	Open   float64 `json:"open"`
	High   float64 `json:"high"`
	Low    float64 `json:"low"`
	Close  float64 `json:"close"`
	Volume int64   `json:"volume"`
}

type seriesResponse struct {
	Type       string           `json:"type"`
	Symbol     string           `json:"symbol"`
	Resolution string           `json:"resolution"`
	Candles    []candleResponse `json:"candles"`
	FetchedAt  time.Time        `json:"fetchedAt"`
}

// Index handles GET /market/indices/:name.
func (h *MarketHandler) Index(c *gin.Context) {
	name := strings.ToUpper(c.Param("name"))
	if !market.ValidSymbol(name) {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid index name")
		return
	}
	s, err := h.q.Index(c.Request.Context(), name)
	if h.handleErr(c, err) {
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, indexResponse{
		Name: s.Name, Value: s.Value, PriorValue: s.PriorValue, Change: s.Change, ChangePercent: s.ChangePercent,
		High: s.High, Low: s.Low, TotalVolume: s.TotalVolume, TotalValue: s.TotalValue,
		Advancers: s.Advancers, Decliners: s.Decliners, Unchanged: s.Unchanged,
		CeilingCount: s.CeilingCount, FloorCount: s.FloorCount, Time: s.Time, FetchedAt: s.FetchedAt,
	})
}

// OHLC handles GET /market/ohlc?type=INDEX&symbol=VNINDEX&resolution=1D.
func (h *MarketHandler) OHLC(c *gin.Context) {
	typ := strings.ToUpper(c.DefaultQuery("type", "STOCK"))
	symbol := strings.ToUpper(c.Query("symbol"))
	res := c.DefaultQuery("resolution", "1D")
	if !market.ValidType(typ) || !market.ValidSymbol(symbol) || !market.ValidResolution(res) {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid type, symbol or resolution")
		return
	}
	s, err := h.q.Series(c.Request.Context(), typ, symbol, res)
	if h.handleErr(c, err) {
		return
	}
	out := make([]candleResponse, len(s.Candles))
	for i, k := range s.Candles {
		out[i] = candleResponse{Time: k.Time.Unix(), Open: k.Open, High: k.High, Low: k.Low, Close: k.Close, Volume: k.Volume}
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, seriesResponse{Type: s.Type, Symbol: s.Symbol, Resolution: s.Resolution, Candles: out, FetchedAt: s.FetchedAt})
}

func (h *MarketHandler) handleErr(c *gin.Context, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, market.ErrNoData) {
		httpx.AbortError(c, http.StatusNotFound, CodeNoData, "no data yet")
		return true
	}
	h.log.ErrorContext(c.Request.Context(), "market query failed", "err", err, "request_id", httpx.RequestIDOf(c))
	httpx.AbortError(c, http.StatusInternalServerError, httpx.CodeInternal, "internal error")
	return true
}
