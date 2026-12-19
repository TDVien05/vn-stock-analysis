// Package http exposes the saved screener filters. Only this package (and platform/httpx) imports Gin.
package http

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"stock-analysis/backend/internal/platform/httpx"
	"stock-analysis/backend/internal/screener/domain"
	"stock-analysis/backend/internal/screener/port/in"
)

// Feature error codes the frontend maps to messages.
const (
	CodeNameTaken      = "name_taken"
	CodeTooManyFilters = "too_many_filters"
)

const maxBody = 4 << 10 // a filter is a few hundred bytes

// Deps is what the screener routes need.
type Deps struct {
	Log *slog.Logger
	UC  in.UseCase
	// Auth rejects anonymous callers; UserID reads the caller's id afterwards (from the auth feature).
	Auth   gin.HandlerFunc
	UserID func(*gin.Context) string
	// Max is the per-user limit, shown to the client.
	Max int
}

// Routes registers /screener on the API group.
func Routes(v1 *gin.RouterGroup, d Deps) {
	h := &handler{Deps: d}
	g := v1.Group("/screener", d.Auth)
	g.GET("/filters", h.list)
	g.POST("/filters", h.create)
	g.DELETE("/filters/:id", h.remove)
}

type handler struct{ Deps }

type filterDTO struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Criteria  domain.Criteria `json:"criteria"`
	CreatedAt time.Time       `json:"createdAt"`
}

func toDTO(f domain.Filter) filterDTO {
	return filterDTO{ID: f.ID, Name: f.Name, Criteria: f.Criteria, CreatedAt: f.CreatedAt}
}

func (h *handler) list(c *gin.Context) {
	list, err := h.UC.List(c.Request.Context(), h.UserID(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	out := make([]filterDTO, len(list))
	for i, f := range list {
		out[i] = toDTO(f)
	}
	c.JSON(http.StatusOK, gin.H{"filters": out, "max": h.Max})
}

type createRequest struct {
	Name     string          `json:"name"`
	Criteria domain.Criteria `json:"criteria"`
}

func (h *handler) create(c *gin.Context) {
	var req createRequest
	dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, maxBody))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid request body")
		return
	}
	f, err := h.UC.Create(c.Request.Context(), h.UserID(c), req.Name, req.Criteria)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toDTO(f))
}

func (h *handler) remove(c *gin.Context) {
	if err := h.UC.Delete(c.Request.Context(), h.UserID(c), c.Param("id")); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// fail maps a domain error to the standard error body.
func (h *handler) fail(c *gin.Context, err error) {
	status, code, msg := http.StatusInternalServerError, httpx.CodeInternal, "internal error"
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status, code, msg = http.StatusNotFound, httpx.CodeNotFound, "filter not found"
	case errors.Is(err, domain.ErrInvalidName), errors.Is(err, domain.ErrInvalidCriteria):
		status, code, msg = http.StatusBadRequest, httpx.CodeValidation, err.Error()
	case errors.Is(err, domain.ErrNameTaken):
		status, code, msg = http.StatusConflict, CodeNameTaken, err.Error()
	case errors.Is(err, domain.ErrTooManyFilters):
		status, code, msg = http.StatusUnprocessableEntity, CodeTooManyFilters, err.Error()
	default:
		h.Log.Error("screener request failed", "request_id", httpx.RequestIDOf(c), "err", err)
	}
	httpx.AbortError(c, status, code, msg)
}
