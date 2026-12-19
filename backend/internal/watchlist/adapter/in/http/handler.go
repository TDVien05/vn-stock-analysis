// Package http exposes watchlists over HTTP. Only this package (and platform/httpx) imports Gin.
package http

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"stock-analysis/backend/internal/platform/httpx"
	"stock-analysis/backend/internal/watchlist/domain"
	"stock-analysis/backend/internal/watchlist/port/in"
)

// Feature error codes the frontend maps to messages.
const (
	CodeNameTaken          = "name_taken"
	CodeTooManyLists       = "too_many_lists"
	CodeTooManyItems       = "too_many_items"
	CodeUnknownSymbol      = "unknown_symbol"
	CodeCatalogUnavailable = "catalog_unavailable"
)

// Deps is what the watchlist routes need.
type Deps struct {
	Log *slog.Logger
	UC  in.UseCase
	// Auth rejects anonymous callers; UserID reads the caller's id afterwards. Both come from the
	// auth feature through bootstrap.
	Auth   gin.HandlerFunc
	UserID func(*gin.Context) string
}

// Routes registers /watchlists on the API group.
func Routes(v1 *gin.RouterGroup, d Deps) {
	h := &handler{uc: d.UC, userID: d.UserID, log: d.Log}
	g := v1.Group("/watchlists", d.Auth, httpx.LimitBody(httpx.MaxJSONBody))
	g.GET("", h.list)
	g.POST("", h.create)
	g.PATCH("/:id", h.rename)
	g.DELETE("/:id", h.remove)
	g.PUT("/:id/symbols/:symbol", h.addSymbol)
	g.DELETE("/:id/symbols/:symbol", h.removeSymbol)
}

type handler struct {
	uc     in.UseCase
	userID func(*gin.Context) string
	log    *slog.Logger
}

type itemDTO struct {
	Symbol  string    `json:"symbol"`
	AddedAt time.Time `json:"addedAt"`
}

type watchlistDTO struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Symbols   []itemDTO `json:"symbols"`
	CreatedAt time.Time `json:"createdAt"`
}

func toDTO(w domain.Watchlist) watchlistDTO {
	items := make([]itemDTO, len(w.Items))
	for i, it := range w.Items {
		items[i] = itemDTO{Symbol: it.Symbol, AddedAt: it.AddedAt}
	}
	return watchlistDTO{ID: w.ID, Name: w.Name, Symbols: items, CreatedAt: w.CreatedAt}
}

type nameRequest struct {
	Name string `json:"name"`
}

func (h *handler) list(c *gin.Context) {
	lists, err := h.uc.List(c.Request.Context(), h.userID(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	out := make([]watchlistDTO, len(lists))
	for i, l := range lists {
		out[i] = toDTO(l)
	}
	c.JSON(http.StatusOK, gin.H{"watchlists": out})
}

func (h *handler) create(c *gin.Context) {
	var req nameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid request body")
		return
	}
	l, err := h.uc.Create(c.Request.Context(), h.userID(c), req.Name)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toDTO(l))
}

func (h *handler) rename(c *gin.Context) {
	var req nameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid request body")
		return
	}
	l, err := h.uc.Rename(c.Request.Context(), h.userID(c), c.Param("id"), req.Name)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toDTO(l))
}

func (h *handler) remove(c *gin.Context) {
	if err := h.uc.Delete(c.Request.Context(), h.userID(c), c.Param("id")); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *handler) addSymbol(c *gin.Context) {
	l, err := h.uc.AddSymbol(c.Request.Context(), h.userID(c), c.Param("id"), c.Param("symbol"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toDTO(l))
}

func (h *handler) removeSymbol(c *gin.Context) {
	l, err := h.uc.RemoveSymbol(c.Request.Context(), h.userID(c), c.Param("id"), c.Param("symbol"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toDTO(l))
}

// fail maps a domain error to the standard error body. Unknown errors are logged without details
// the user could see.
func (h *handler) fail(c *gin.Context, err error) {
	status, code, msg := http.StatusInternalServerError, httpx.CodeInternal, "internal error"
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status, code, msg = http.StatusNotFound, httpx.CodeNotFound, "watchlist not found"
	case errors.Is(err, domain.ErrInvalidName), errors.Is(err, domain.ErrInvalidSymbol):
		status, code, msg = http.StatusBadRequest, httpx.CodeValidation, err.Error()
	case errors.Is(err, domain.ErrNameTaken):
		status, code, msg = http.StatusConflict, CodeNameTaken, err.Error()
	case errors.Is(err, domain.ErrTooManyLists):
		status, code, msg = http.StatusUnprocessableEntity, CodeTooManyLists, err.Error()
	case errors.Is(err, domain.ErrTooManyItems):
		status, code, msg = http.StatusUnprocessableEntity, CodeTooManyItems, err.Error()
	case errors.Is(err, domain.ErrUnknownSymbol):
		status, code, msg = http.StatusUnprocessableEntity, CodeUnknownSymbol, err.Error()
	case errors.Is(err, domain.ErrCatalogUnavailable):
		status, code, msg = http.StatusServiceUnavailable, CodeCatalogUnavailable, err.Error()
	default:
		h.log.Error("watchlist request failed", "request_id", httpx.RequestIDOf(c), "err", err)
	}
	httpx.AbortError(c, status, code, msg)
}
