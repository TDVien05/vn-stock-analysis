// Package http exposes the news feature over HTTP. Only this package (and platform/httpx) imports Gin.
package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"stock-analysis/backend/internal/news/domain"
	"stock-analysis/backend/internal/news/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

// Feature error codes the frontend maps to messages.
const (
	CodeUnknownSymbol    = "unknown_symbol"
	CodeCatalogDown      = "catalog_unavailable"
	CodeNotConfigured    = "news_not_configured"
	CodeQuota            = "news_quota"
	CodeBusy             = "news_busy"
	CodeSourceFailed     = "news_failed"
	CodeNoNews           = "no_news"
	CodeLLMNotConfigured = "llm_not_configured"
	CodeLLMFailed        = "llm_failed"
)

const (
	// listWindow covers one search with its retries.
	listWindow = time.Minute
	// summaryWindow covers the search, reading the pages and the model's answer (plus one retry when
	// the advice guard trips).
	summaryWindow = 3 * time.Minute
)

// Deps is what the news routes need. Auth comes from the auth feature through bootstrap.
type Deps struct {
	Log    *slog.Logger
	News   in.News
	Auth   gin.HandlerFunc
	UserID func(*gin.Context) string
	// Limits per signed-in user: a search spends TinyFish quota, a summary also money on the model.
	RateLimiter    httpx.RateLimiter
	ListRateMax    int
	SummaryRateMax int
	RateWin        time.Duration
}

// Routes registers /news. Both routes need a signed-in user.
func Routes(v1 *gin.RouterGroup, d Deps) {
	h := &handler{d: d}
	g := v1.Group("/news", d.Auth, httpx.LimitBody(httpx.MaxJSONBody))
	g.GET("/:symbol", h.perUser("news", d.ListRateMax), h.list)
	g.POST("/:symbol/summary", h.perUser("news-summary", d.SummaryRateMax), h.summary)
}

type handler struct{ d Deps }

// perUser limits requests per user (not per IP: many users can share one). Redis down lets the
// request through, like httpx.RateLimit.
func (h *handler) perUser(name string, limit int) gin.HandlerFunc {
	return func(c *gin.Context) {
		if h.d.RateLimiter == nil || limit <= 0 {
			c.Next()
			return
		}
		ctx, cancel := context.WithTimeout(c.Request.Context(), 500*time.Millisecond)
		defer cancel()
		ok, err := h.d.RateLimiter.Allow(ctx, name+":user:"+h.d.UserID(c), limit, h.d.RateWin)
		if err != nil {
			h.d.Log.WarnContext(c.Request.Context(), "rate limiter unavailable", "err", err, "request_id", httpx.RequestIDOf(c))
			c.Next()
			return
		}
		if !ok {
			c.Header("Retry-After", strconv.Itoa(int(h.d.RateWin.Seconds())))
			httpx.AbortError(c, http.StatusTooManyRequests, httpx.CodeRateLimited, "too many requests")
			return
		}
		c.Next()
	}
}

func (h *handler) list(c *gin.Context) {
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(listWindow + 10*time.Second))
	ctx, cancel := context.WithTimeout(c.Request.Context(), listWindow)
	defer cancel()
	d, err := h.d.News.Articles(ctx, c.Param("symbol"))
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, digestDTO{Symbol: d.Symbol, Articles: toArticles(d.Articles), FetchedAt: d.FetchedAt})
}

func (h *handler) summary(c *gin.Context) {
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(summaryWindow))
	var body struct {
		Locale string `json:"locale"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid request body")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), summaryWindow-10*time.Second)
	defer cancel()
	s, err := h.d.News.Summarize(ctx, c.Param("symbol"), body.Locale)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, summaryDTO{
		Symbol: s.Symbol, Locale: s.Locale, Text: s.Text, Model: s.Model, GeneratedAt: s.GeneratedAt,
		Sources: toArticles(s.Sources),
	})
}

func (h *handler) fail(c *gin.Context, err error) {
	status, code, msg := http.StatusInternalServerError, httpx.CodeInternal, "internal error"
	warn := false
	switch {
	case errors.Is(err, domain.ErrInvalidSymbol):
		status, code, msg = http.StatusUnprocessableEntity, httpx.CodeValidation, err.Error()
	case errors.Is(err, domain.ErrUnknownSymbol):
		status, code, msg = http.StatusNotFound, CodeUnknownSymbol, "symbol is not listed"
	case errors.Is(err, domain.ErrCatalogDown):
		status, code, msg = http.StatusServiceUnavailable, CodeCatalogDown, "the symbol listing is not loaded yet"
	case errors.Is(err, domain.ErrNoNews):
		status, code, msg = http.StatusNotFound, CodeNoNews, "no recent news for this symbol"
	case errors.Is(err, domain.ErrNotConfigured):
		status, code, msg = http.StatusServiceUnavailable, CodeNotConfigured, "news search is not configured"
	case errors.Is(err, domain.ErrQuota):
		status, code, msg, warn = http.StatusServiceUnavailable, CodeQuota, "news search quota used up for today", true
	case errors.Is(err, domain.ErrBusy):
		c.Header("Retry-After", "60")
		status, code, msg, warn = http.StatusServiceUnavailable, CodeBusy, "news search is busy, try again in a minute", true
	case errors.Is(err, domain.ErrLLMNotConfigured):
		status, code, msg = http.StatusServiceUnavailable, CodeLLMNotConfigured, "the AI model is not configured"
	case errors.Is(err, domain.ErrLLMFailed), errors.Is(err, domain.ErrAdvice):
		status, code, msg, warn = http.StatusBadGateway, CodeLLMFailed, "the AI model could not answer", true
	case errors.Is(err, context.Canceled):
		// The client went away; nobody reads this answer.
		status, code, msg = http.StatusServiceUnavailable, httpx.CodeInternal, "request cancelled"
	case errors.Is(err, domain.ErrSourceFailed), errors.Is(err, context.DeadlineExceeded):
		status, code, msg, warn = http.StatusBadGateway, CodeSourceFailed, "news search failed", true
	}
	// The error carries the operation and status, never the API key, the prompt or the answer.
	switch {
	case status == http.StatusInternalServerError:
		h.d.Log.ErrorContext(c.Request.Context(), "news request failed", "err", err, "request_id", httpx.RequestIDOf(c))
	case warn:
		h.d.Log.WarnContext(c.Request.Context(), "news request failed", "err", err, "request_id", httpx.RequestIDOf(c))
	}
	httpx.AbortError(c, status, code, msg)
}
