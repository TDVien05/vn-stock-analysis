package http

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

// StreamingHandler serves the list of symbols that get realtime data.
type StreamingHandler struct {
	uc  in.StreamingQuery
	log *slog.Logger
}

// NewStreamingHandler builds the handler.
func NewStreamingHandler(uc in.StreamingQuery, log *slog.Logger) *StreamingHandler {
	return &StreamingHandler{uc: uc, log: log}
}

// List handles GET /market/streaming.
func (h *StreamingHandler) List(c *gin.Context) {
	syms, err := h.uc.Streaming(c.Request.Context())
	if err != nil {
		h.log.Error("read streaming symbols failed", "request_id", httpx.RequestIDOf(c), "err", err)
		httpx.AbortError(c, http.StatusInternalServerError, httpx.CodeInternal, "internal error")
		return
	}
	if syms == nil {
		syms = []string{}
	}
	c.JSON(http.StatusOK, gin.H{"symbols": syms})
}
