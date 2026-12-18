package http

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

// CalendarHandler serves whether the market is open. Public.
type CalendarHandler struct {
	uc  in.MarketStatusQuery
	log *slog.Logger
}

// NewCalendarHandler builds the handler.
func NewCalendarHandler(uc in.MarketStatusQuery, log *slog.Logger) *CalendarHandler {
	return &CalendarHandler{uc: uc, log: log}
}

type statusResponse struct {
	Open            bool       `json:"open"`
	Phase           string     `json:"phase"`
	WorkingDay      bool       `json:"workingDay"`
	NextWorkingDate string     `json:"nextWorkingDate"`
	SessionTime     *time.Time `json:"sessionTime"`
}

// Status handles GET /market/status.
func (h *CalendarHandler) Status(c *gin.Context) {
	s, err := h.uc.Status(c.Request.Context())
	if err != nil {
		h.log.Error("read market status failed", "request_id", httpx.RequestIDOf(c), "err", err)
		httpx.AbortError(c, http.StatusInternalServerError, httpx.CodeInternal, "internal error")
		return
	}
	c.JSON(http.StatusOK, statusResponse{
		Open: s.Open, Phase: string(s.Phase), WorkingDay: s.WorkingDay,
		NextWorkingDate: s.NextWorkingDate, SessionTime: s.SessionTime,
	})
}
