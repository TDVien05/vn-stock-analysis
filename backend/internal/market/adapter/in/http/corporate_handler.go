package http

import (
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

// CorporateHandler serves upcoming corporate events of one symbol. Public.
type CorporateHandler struct {
	q   in.CorporateQuery
	log *slog.Logger
}

// NewCorporateHandler builds the handler.
func NewCorporateHandler(q in.CorporateQuery, log *slog.Logger) *CorporateHandler {
	return &CorporateHandler{q: q, log: log}
}

type eventDTO struct {
	Name        string  `json:"name"`
	ExDate      string  `json:"exDate"`
	RecordDate  *string `json:"recordDate"`
	ProcessDate *string `json:"processDate"`
	Description string  `json:"description"`
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Events handles GET /market/stocks/:symbol/events.
func (h *CorporateHandler) Events(c *gin.Context) {
	symbol := strings.ToUpper(c.Param("symbol"))
	if !market.ValidSymbol(symbol) {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid symbol")
		return
	}
	evs, at, err := h.q.Events(c.Request.Context(), symbol)
	if err != nil {
		if isNoData(err) {
			httpx.AbortError(c, http.StatusNotFound, CodeNoData, "no data yet")
			return
		}
		h.log.ErrorContext(c.Request.Context(), "corporate events query failed", "err", err, "request_id", httpx.RequestIDOf(c))
		httpx.AbortError(c, http.StatusInternalServerError, httpx.CodeInternal, "internal error")
		return
	}
	out := make([]eventDTO, len(evs))
	for i, e := range evs {
		out[i] = eventDTO{Name: e.Name, ExDate: e.ExDate, RecordDate: nullable(e.RecordDate), ProcessDate: nullable(e.ProcessDate), Description: e.Description}
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, struct {
		Symbol    string     `json:"symbol"`
		Events    []eventDTO `json:"events"`
		FetchedAt time.Time  `json:"fetchedAt"`
	}{symbol, out, at})
}
