// Package http exposes alerts and notifications over HTTP. Only this package (and platform/httpx) imports Gin.
package http

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"stock-analysis/backend/internal/alert/domain"
	"stock-analysis/backend/internal/alert/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

// Feature error codes the frontend maps to messages.
const (
	CodeUnknownSymbol      = "unknown_symbol"
	CodeTooManyAlerts      = "too_many_alerts"
	CodeDuplicate          = "duplicate_alert"
	CodeAlreadyMet         = "already_met"
	CodeCatalogUnavailable = "catalog_unavailable"
)

// Deps is what the alert routes need.
type Deps struct {
	Log *slog.Logger
	UC  in.UseCase
	// Auth rejects anonymous callers; UserID reads the caller's id afterwards. Both come from the
	// auth feature through bootstrap.
	Auth   gin.HandlerFunc
	UserID func(*gin.Context) string
	// EmailEnabled and Max are shown to the client: whether email can be sent, and the per-user limit.
	EmailEnabled bool
	Max          int
}

// Routes registers /alerts and /notifications on the API group.
func Routes(v1 *gin.RouterGroup, d Deps) {
	h := &handler{Deps: d}
	g := v1.Group("/alerts", d.Auth, httpx.LimitBody(httpx.MaxJSONBody))
	g.GET("", h.list)
	g.POST("", h.create)
	g.PATCH("/:id", h.update)
	g.DELETE("/:id", h.remove)
	n := v1.Group("/notifications", d.Auth, httpx.LimitBody(httpx.MaxJSONBody))
	n.GET("", h.notifications)
	n.POST("/read", h.markRead)
}

type handler struct{ Deps }

type alertDTO struct {
	ID              string     `json:"id"`
	Symbol          string     `json:"symbol"`
	Kind            string     `json:"kind"`
	Threshold       float64    `json:"threshold"`
	Email           bool       `json:"email"`
	Active          bool       `json:"active"`
	CreatedAt       time.Time  `json:"createdAt"`
	LastTriggeredAt *time.Time `json:"lastTriggeredAt"`
}

func toAlertDTO(a domain.Alert) alertDTO {
	return alertDTO{ID: a.ID, Symbol: a.Symbol, Kind: string(a.Kind), Threshold: a.Threshold, Email: a.Email,
		Active: a.Active, CreatedAt: a.CreatedAt, LastTriggeredAt: a.LastTriggeredAt}
}

type notificationDTO struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Symbol    string    `json:"symbol"`
	Threshold float64   `json:"threshold"`
	Value     float64   `json:"value"`
	Title     string    `json:"title"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"createdAt"`
	Read      bool      `json:"read"`
}

func (h *handler) list(c *gin.Context) {
	list, err := h.UC.List(c.Request.Context(), h.UserID(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	out := make([]alertDTO, len(list))
	for i, a := range list {
		out[i] = toAlertDTO(a)
	}
	c.JSON(http.StatusOK, gin.H{"alerts": out, "emailEnabled": h.EmailEnabled, "max": h.Max})
}

type createRequest struct {
	Symbol    string  `json:"symbol"`
	Kind      string  `json:"kind"`
	Threshold float64 `json:"threshold"`
	Email     bool    `json:"email"`
	Locale    string  `json:"locale"`
}

func (h *handler) create(c *gin.Context) {
	var req createRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid request body")
		return
	}
	a, err := h.UC.Create(c.Request.Context(), h.UserID(c), req.Symbol, domain.Kind(req.Kind), req.Threshold, req.Email, req.Locale)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toAlertDTO(a))
}

type updateRequest struct {
	Threshold *float64 `json:"threshold"`
	Active    *bool    `json:"active"`
	Email     *bool    `json:"email"`
}

func (h *handler) update(c *gin.Context) {
	var req updateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid request body")
		return
	}
	a, err := h.UC.Update(c.Request.Context(), h.UserID(c), c.Param("id"),
		domain.Patch{Threshold: req.Threshold, Active: req.Active, Email: req.Email})
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toAlertDTO(a))
}

func (h *handler) remove(c *gin.Context) {
	if err := h.UC.Delete(c.Request.Context(), h.UserID(c), c.Param("id")); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *handler) notifications(c *gin.Context) {
	list, unread, err := h.UC.Notifications(c.Request.Context(), h.UserID(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	out := make([]notificationDTO, len(list))
	for i, n := range list {
		out[i] = notificationDTO{ID: n.ID, Kind: string(n.Kind), Symbol: n.Symbol, Threshold: n.Threshold,
			Value: n.Value, Title: n.Title, URL: n.URL, CreatedAt: n.CreatedAt, Read: n.ReadAt != nil}
	}
	c.JSON(http.StatusOK, gin.H{"notifications": out, "unread": unread})
}

type readRequest struct {
	UpTo time.Time `json:"upTo"`
}

func (h *handler) markRead(c *gin.Context) {
	var req readRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.UpTo.IsZero() {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "upTo must be an RFC 3339 time")
		return
	}
	if err := h.UC.MarkRead(c.Request.Context(), h.UserID(c), req.UpTo); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// fail maps a domain error to the standard error body. Unknown errors are logged without details
// the user could see.
func (h *handler) fail(c *gin.Context, err error) {
	status, code, msg := http.StatusInternalServerError, httpx.CodeInternal, "internal error"
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status, code, msg = http.StatusNotFound, httpx.CodeNotFound, "alert not found"
	case errors.Is(err, domain.ErrInvalidSymbol), errors.Is(err, domain.ErrInvalidKind), errors.Is(err, domain.ErrInvalidThreshold):
		status, code, msg = http.StatusBadRequest, httpx.CodeValidation, err.Error()
	case errors.Is(err, domain.ErrDuplicate):
		status, code, msg = http.StatusConflict, CodeDuplicate, err.Error()
	case errors.Is(err, domain.ErrUnknownSymbol):
		status, code, msg = http.StatusUnprocessableEntity, CodeUnknownSymbol, err.Error()
	case errors.Is(err, domain.ErrTooManyAlerts):
		status, code, msg = http.StatusUnprocessableEntity, CodeTooManyAlerts, err.Error()
	case errors.Is(err, domain.ErrAlreadyMet):
		status, code, msg = http.StatusUnprocessableEntity, CodeAlreadyMet, err.Error()
	case errors.Is(err, domain.ErrCatalogUnavailable):
		status, code, msg = http.StatusServiceUnavailable, CodeCatalogUnavailable, err.Error()
	default:
		h.Log.Error("alert request failed", "request_id", httpx.RequestIDOf(c), "err", err)
	}
	httpx.AbortError(c, status, code, msg)
}
