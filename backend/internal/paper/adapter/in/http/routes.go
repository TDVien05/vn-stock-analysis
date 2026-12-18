// Package http exposes virtual trading. Every route needs a signed-in user, and the user id comes only
// from the access token. Only this package (and platform/httpx) imports Gin.
package http

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"stock-analysis/backend/internal/paper/domain"
	"stock-analysis/backend/internal/paper/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

// Deps is what the routes need.
type Deps struct {
	Log    *slog.Logger
	UC     in.UseCase
	Auth   gin.HandlerFunc
	UserID func(*gin.Context) string
}

// Routes registers /paper on the API group.
func Routes(v1 *gin.RouterGroup, d Deps) {
	h := &handler{d: d}
	g := v1.Group("/paper", d.Auth, func(c *gin.Context) { c.Header("Cache-Control", "private, no-store") })
	g.GET("", h.account)
	g.POST("/orders", h.order)
	g.POST("/reset", h.reset)
}

type handler struct{ d Deps }

type orderRequest struct {
	Symbol   string `json:"symbol"`
	Side     string `json:"side"`
	Quantity int64  `json:"quantity"`
}

type fillDTO struct {
	ID         string     `json:"id"`
	Symbol     string     `json:"symbol"`
	Side       string     `json:"side"`
	Quantity   int64      `json:"quantity"`
	Price      int64      `json:"price"`
	Fee        int64      `json:"fee"`
	Tax        int64      `json:"tax"`
	FilledAt   time.Time  `json:"filledAt"`
	SellableAt *time.Time `json:"sellableAt"`
	PnL        *int64     `json:"pnl"`
}

type holdingDTO struct {
	Symbol        string     `json:"symbol"`
	Quantity      int64      `json:"quantity"`
	Sellable      int64      `json:"sellable"`
	AvgCost       int64      `json:"avgCost"`
	Cost          int64      `json:"cost"`
	Last          *int64     `json:"last"`
	Value         *int64     `json:"value"`
	Unrealized    *int64     `json:"unrealized"`
	UnrealizedPct *float64   `json:"unrealizedPct"`
	NextArrival   *time.Time `json:"nextArrival"`
}

type accountDTO struct {
	InitialCash int64        `json:"initialCash"`
	Cash        int64        `json:"cash"`
	Realized    int64        `json:"realized"`
	Total       *int64       `json:"total"`
	PnL         *int64       `json:"pnl"`
	PnLPct      *float64     `json:"pnlPct"`
	Holdings    []holdingDTO `json:"holdings"`
	Fills       []fillDTO    `json:"fills"`
	Market      struct {
		Open            bool   `json:"open"`
		Phase           string `json:"phase"`
		NextWorkingDate string `json:"nextWorkingDate"`
	} `json:"market"`
	Rules struct {
		Lot    int   `json:"lot"`
		FeeBps int64 `json:"feeBps"`
		TaxBps int64 `json:"taxBps"`
	} `json:"rules"`
}

func toFill(f domain.Fill) fillDTO {
	return fillDTO{ID: f.ID, Symbol: f.Symbol, Side: f.Side, Quantity: f.Quantity, Price: f.Price, Fee: f.Fee,
		Tax: f.Tax, FilledAt: f.FilledAt, SellableAt: f.SellableAt, PnL: f.PnL}
}

func pct(part, whole int64) *float64 {
	if whole == 0 {
		return nil
	}
	v := float64(part) / float64(whole) * 100
	return &v
}

func toAccount(a in.Account) accountDTO {
	d := accountDTO{InitialCash: a.InitialCash, Cash: a.Cash, Realized: a.Realized, Total: a.Total,
		Holdings: []holdingDTO{}, Fills: []fillDTO{}}
	if a.Total != nil {
		pnl := *a.Total - a.InitialCash
		d.PnL, d.PnLPct = &pnl, pct(pnl, a.InitialCash)
	}
	for _, h := range a.Holdings {
		x := holdingDTO{Symbol: h.Symbol, Quantity: h.Quantity, Sellable: h.Sellable, AvgCost: h.AvgCost(),
			Cost: h.Cost, Last: h.Last, Value: h.Value, NextArrival: h.NextArrival}
		if h.Value != nil {
			u := *h.Value - h.Cost
			x.Unrealized, x.UnrealizedPct = &u, pct(u, h.Cost)
		}
		d.Holdings = append(d.Holdings, x)
	}
	for _, f := range a.Fills {
		d.Fills = append(d.Fills, toFill(f))
	}
	d.Market.Open, d.Market.Phase, d.Market.NextWorkingDate = a.Market.Matching, a.Market.Phase, a.Market.NextWorkingDate
	d.Rules.Lot, d.Rules.FeeBps, d.Rules.TaxBps = domain.LotSize, domain.FeeBps, domain.TaxBps
	return d
}

func (h *handler) account(c *gin.Context) {
	a, err := h.d.UC.Account(c.Request.Context(), h.d.UserID(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toAccount(a))
}

func (h *handler) order(c *gin.Context) {
	var req orderRequest
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<10)
	if err := c.ShouldBindJSON(&req); err != nil {
		h.fail(c, domain.ErrInvalid)
		return
	}
	fill, err := h.d.UC.Order(c.Request.Context(), h.d.UserID(c),
		domain.Order{Symbol: req.Symbol, Side: req.Side, Quantity: req.Quantity})
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toFill(fill))
}

func (h *handler) reset(c *gin.Context) {
	if err := h.d.UC.Reset(c.Request.Context(), h.d.UserID(c)); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

var failures = []struct {
	err    error
	status int
	code   string
}{
	{domain.ErrInvalid, http.StatusBadRequest, "validation_error"},
	{domain.ErrUnknownSymbol, http.StatusBadRequest, "unknown_symbol"},
	{domain.ErrMarketClosed, http.StatusConflict, "market_closed"},
	{domain.ErrInsufficientCash, http.StatusConflict, "insufficient_cash"},
	{domain.ErrInsufficientShares, http.StatusConflict, "insufficient_shares"},
	{domain.ErrNotSettled, http.StatusConflict, "not_settled"},
	{domain.ErrTooManyOrders, http.StatusConflict, "too_many_orders"},
	{domain.ErrPriceUnavailable, http.StatusServiceUnavailable, "price_unavailable"},
	{domain.ErrCalendarUnavailable, http.StatusServiceUnavailable, "calendar_unavailable"},
}

func (h *handler) fail(c *gin.Context, err error) {
	for _, f := range failures {
		if errors.Is(err, f.err) {
			httpx.AbortError(c, f.status, f.code, f.err.Error())
			return
		}
	}
	h.d.Log.ErrorContext(c.Request.Context(), "paper request failed", "err", err, "request_id", httpx.RequestIDOf(c))
	httpx.AbortError(c, http.StatusInternalServerError, httpx.CodeInternal, "internal error")
}
