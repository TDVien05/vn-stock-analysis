// Package http exposes the insight feature over HTTP. Only this package (and platform/httpx) imports Gin.
package http

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"stock-analysis/backend/internal/insight/domain"
	"stock-analysis/backend/internal/insight/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

// Feature error codes the frontend maps to messages.
const (
	CodeNoData           = "no_data"
	CodeLLMNotConfigured = "llm_not_configured"
	CodeLLMFailed        = "llm_failed"
	CodeAdviceBlocked    = "advice_blocked"
	CodeUnverified       = "answer_unverified"
	CodeChartType        = "image_type"
	CodeChartTooLarge    = "image_too_large"
	CodeChartSize        = "image_size"
)

// readingWindow covers the model's answer time, plus one retry when the advice guard trips.
const readingWindow = 3 * time.Minute

// Deps is what the insight routes need. Auth comes from the auth feature through bootstrap.
type Deps struct {
	Log     *slog.Logger
	Analyst in.Analyst
	Auth    gin.HandlerFunc
	// IsAdmin tells whether the caller is the admin, who also gets a buy / not-yet conclusion.
	IsAdmin func(*gin.Context) bool
	// UserID is the signed-in caller's id (after Auth).
	UserID func(*gin.Context) string
	// RateLimiter guards the reading, which costs money per call.
	RateLimiter httpx.RateLimiter
	RateMax     int
	RateWin     time.Duration
}

// Routes registers /insight. The snapshot is free and public like other market data; the AI reading
// needs a signed-in user and is rate limited.
func Routes(v1 *gin.RouterGroup, d Deps) {
	h := &handler{d: d}
	// The chart route reads a picture, so the JSON body limit sits on the other routes only.
	g := v1.Group("/insight")
	json := httpx.LimitBody(httpx.MaxJSONBody)
	g.GET("/:symbol", json, h.snapshot)
	g.POST("/:symbol/analysis", json, d.Auth, httpx.RateLimit(d.RateLimiter, "insight", d.RateMax, d.RateWin, d.Log), h.analyze)
	g.POST("/:symbol/ask", json, d.Auth, httpx.RateLimit(d.RateLimiter, "insight-ask", d.RateMax, d.RateWin, d.Log), h.ask)

	// Saved readings are private. A static "saved" wins over ":symbol" in gin (the case differs from any ticker: tickers are upper case).
	s := g.Group("/saved", d.Auth, func(c *gin.Context) { c.Header("Cache-Control", "private, no-store") })
	s.GET("", h.savedList)
	s.GET("/:id", h.savedOne)
	s.DELETE("/:id", h.savedDelete)
	s.PUT("/:id/chart", httpx.RateLimit(d.RateLimiter, "insight-chart", d.RateMax, d.RateWin, d.Log), h.chartPut)
	s.GET("/:id/chart", h.chartGet)
}

type handler struct{ d Deps }

func (h *handler) snapshot(c *gin.Context) {
	s, err := h.d.Analyst.Snapshot(c.Request.Context(), c.Param("symbol"))
	if err != nil {
		h.fail(c, err)
		return
	}
	crit := make(map[string][]criterionDTO, len(s.Criteria))
	for st, list := range s.Criteria {
		crit[string(st)] = toCriteriaDTO(list)
	}
	c.JSON(http.StatusOK, snapshotDTO{Symbol: s.Symbol, Technical: toTechnicalDTO(s.Technical), Data: toDataDTO(s.Data), Criteria: crit})
}

func (h *handler) analyze(c *gin.Context) {
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(readingWindow))
	var body struct {
		Style  string `json:"style"`
		Margin bool   `json:"margin"`
		Locale string `json:"locale"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid request body")
		return
	}
	style, err := domain.ParseStyle(body.Style)
	if err != nil {
		h.fail(c, err)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), readingWindow-10*time.Second)
	defer cancel()
	a, err := h.d.Analyst.Analyze(ctx, domain.Request{Symbol: c.Param("symbol"), Style: style, Margin: body.Margin, Locale: body.Locale,
		Verdict: h.d.IsAdmin != nil && h.d.IsAdmin(c), UserID: h.d.UserID(c)})
	if err != nil {
		h.fail(c, err)
		return
	}
	dto := analysisDTO{
		Symbol: a.Symbol, Style: string(a.Style), Margin: a.Margin, Locale: a.Locale, Text: a.Text, Model: a.Model,
		GeneratedAt: a.GeneratedAt, Technical: toTechnicalDTO(a.Technical), Data: toDataDTO(a.Data), Sections: a.Sections,
		Criteria: toCriteriaDTO(a.Criteria), Verdict: string(a.Verdict), DroppedParts: a.Dropped, HasChart: a.HasChart,
	}
	if a.SavedID != "" {
		dto.SavedID = &a.SavedID
	}
	c.JSON(http.StatusOK, dto)
}

func (h *handler) savedList(c *gin.Context) {
	list, err := h.d.Analyst.Saved(c.Request.Context(), h.d.UserID(c), c.Query("symbol"))
	if err != nil {
		h.fail(c, err)
		return
	}
	items := make([]savedItemDTO, len(list))
	for i, r := range list {
		items[i] = toSavedItemDTO(r)
	}
	c.JSON(http.StatusOK, items)
}

func (h *handler) savedOne(c *gin.Context) {
	r, err := h.d.Analyst.SavedOne(c.Request.Context(), h.d.UserID(c), c.Param("id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toSavedDTO(r))
}

func (h *handler) savedDelete(c *gin.Context) {
	if err := h.d.Analyst.DeleteSaved(c.Request.Context(), h.d.UserID(c), c.Param("id")); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// chartPut takes the PNG as the raw request body. A reading that already has a picture keeps it (200, unchanged).
func (h *handler) chartPut(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, domain.MaxChartBytes)
	data, err := io.ReadAll(c.Request.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			err = domain.ErrChartTooLarge
		}
		h.fail(c, err)
		return
	}
	r, err := h.d.Analyst.AttachChart(c.Request.Context(), h.d.UserID(c), c.Param("id"), data)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, chartDTO{HasChart: r.ChartKey != "", CapturedAt: r.ChartCapturedAt})
}

func (h *handler) chartGet(c *gin.Context) {
	data, ctype, err := h.d.Analyst.SavedChart(c.Request.Context(), h.d.UserID(c), c.Param("id"))
	if err != nil {
		h.fail(c, err)
		return
	}
	// The type was decided from the file's content at upload; never let the browser guess another.
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Length", strconv.Itoa(len(data)))
	c.Data(http.StatusOK, ctype, data)
}

func (h *handler) ask(c *gin.Context) {
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(readingWindow))
	var body struct {
		Question string `json:"question"`
		Locale   string `json:"locale"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid request body")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), readingWindow-10*time.Second)
	defer cancel()
	a, err := h.d.Analyst.Ask(ctx, domain.Question{Symbol: c.Param("symbol"), Text: body.Question, Locale: body.Locale})
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, answerDTO{
		Symbol: a.Symbol, Question: a.Question, Answer: a.Text, Model: a.Model, GeneratedAt: a.GeneratedAt,
		Data: toDataDTO(a.Data), DroppedParts: a.Dropped,
	})
}

func (h *handler) fail(c *gin.Context, err error) {
	status, code, msg := http.StatusInternalServerError, httpx.CodeInternal, "internal error"
	switch {
	case errors.Is(err, domain.ErrInvalidSymbol), errors.Is(err, domain.ErrInvalidStyle), errors.Is(err, domain.ErrInvalidQuestion):
		status, code, msg = http.StatusUnprocessableEntity, httpx.CodeValidation, err.Error()
	case errors.Is(err, domain.ErrNotFound):
		status, code, msg = http.StatusNotFound, httpx.CodeNotFound, "not found"
	case errors.Is(err, domain.ErrChartType):
		status, code, msg = http.StatusBadRequest, CodeChartType, "the chart picture must be a PNG image"
	case errors.Is(err, domain.ErrChartTooLarge):
		status, code, msg = http.StatusRequestEntityTooLarge, CodeChartTooLarge, "the chart picture is too large"
	case errors.Is(err, domain.ErrChartSize):
		status, code, msg = http.StatusUnprocessableEntity, CodeChartSize, "the chart picture has an unusable size"
	case errors.Is(err, domain.ErrNoData):
		status, code, msg = http.StatusNotFound, CodeNoData, "no price history for this symbol"
	case errors.Is(err, domain.ErrLLMNotConfigured):
		status, code, msg = http.StatusServiceUnavailable, CodeLLMNotConfigured, "the AI model is not configured"
	case errors.Is(err, domain.ErrUnverified):
		status, code, msg = http.StatusBadGateway, CodeUnverified, "the AI answer could not be checked against the data"
		h.d.Log.WarnContext(c.Request.Context(), "insight request failed", "err", err, "request_id", httpx.RequestIDOf(c))
	case errors.Is(err, domain.ErrAdvice):
		status, code, msg = http.StatusBadGateway, CodeAdviceBlocked, "the AI answer was blocked by the content rules"
		h.d.Log.WarnContext(c.Request.Context(), "insight request failed", "err", err, "request_id", httpx.RequestIDOf(c))
	case errors.Is(err, domain.ErrLLMFailed), errors.Is(err, context.DeadlineExceeded):
		status, code, msg = http.StatusBadGateway, CodeLLMFailed, "the AI model could not answer"
		// The error carries the status and the provider's reason, never the key, the prompt or the answer.
		h.d.Log.WarnContext(c.Request.Context(), "insight request failed", "err", err, "request_id", httpx.RequestIDOf(c))
	default:
		h.d.Log.ErrorContext(c.Request.Context(), "insight request failed", "err", err, "request_id", httpx.RequestIDOf(c))
	}
	httpx.AbortError(c, status, code, msg)
}
