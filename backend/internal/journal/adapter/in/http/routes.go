// Package http exposes the trading journal. Every route needs a signed-in user, and the user id comes
// only from the access token. Only this package (and platform/httpx) imports Gin.
package http

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"stock-analysis/backend/internal/journal/domain"
	"stock-analysis/backend/internal/journal/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

// Feature error codes the frontend maps to messages.
const (
	CodeUnknownSymbol      = "unknown_symbol"
	CodeCatalogUnavailable = "catalog_unavailable"
	CodeOversell           = "oversell"
	CodeTooManyTrades      = "too_many_trades"
	CodeTooManyImages      = "too_many_images"
	CodeImageType          = "image_type"
	CodeImageTooLarge      = "image_too_large"
	CodeNothingToReview    = "nothing_to_review"
	CodeLLMNotConfigured   = "llm_not_configured"
	CodeLLMFailed          = "llm_failed"
	CodeImportInvalid      = "import_invalid"
	CodeImportHeader       = "import_header"
	CodeImportUnreadable   = "import_unreadable"
)

// maxImportBytes is the largest CSV an import takes.
const maxImportBytes = 1 << 20

const (
	dateLayout   = "2006-01-02"
	reviewWindow = 3 * time.Minute
	uploadWindow = time.Minute
)

// Deps is what the journal routes need.
type Deps struct {
	Log           *slog.Logger
	UC            in.UseCase
	Auth          gin.HandlerFunc
	UserID        func(*gin.Context) string
	RateLimiter   httpx.RateLimiter
	ReviewRateMax int
	RateWin       time.Duration
	MaxImageBytes int64
}

// Routes registers /journal on the API group.
func Routes(v1 *gin.RouterGroup, d Deps) {
	h := &handler{d: d}
	g := v1.Group("/journal", d.Auth, func(c *gin.Context) { c.Header("Cache-Control", "private, no-store") })
	g.GET("", h.journal)
	g.POST("/trades", h.create)
	g.PUT("/trades/:id", h.update)
	g.DELETE("/trades/:id", h.remove)
	g.POST("/trades/:id/images", h.addImage)
	g.GET("/trades/:id/images/:imageId", h.image)
	g.DELETE("/trades/:id/images/:imageId", h.removeImage)
	g.POST("/review", h.limitReview, h.review)
	g.GET("/export", h.export)
	g.POST("/import", h.importCSV)
}

type handler struct{ d Deps }

type tradeRequest struct {
	Symbol     string   `json:"symbol"`
	Side       string   `json:"side"`
	Date       string   `json:"date"`
	Price      int64    `json:"price"`
	Quantity   int64    `json:"quantity"`
	Fee        int64    `json:"fee"`
	Tax        int64    `json:"tax"`
	Reason     string   `json:"reason"`
	TakeProfit *int64   `json:"takeProfit"`
	StopLoss   *int64   `json:"stopLoss"`
	Emotion    string   `json:"emotion"`
	Tags       []string `json:"tags"`
	Review     string   `json:"review"`
}

type imageDTO struct {
	ID          string `json:"id"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
}

type tradeDTO struct {
	ID         string     `json:"id"`
	Symbol     string     `json:"symbol"`
	Side       string     `json:"side"`
	Date       string     `json:"date"`
	Price      int64      `json:"price"`
	Quantity   int64      `json:"quantity"`
	Fee        int64      `json:"fee"`
	Tax        int64      `json:"tax"`
	Reason     string     `json:"reason"`
	TakeProfit *int64     `json:"takeProfit"`
	StopLoss   *int64     `json:"stopLoss"`
	Emotion    string     `json:"emotion"`
	Tags       []string   `json:"tags"`
	Review     string     `json:"review"`
	Images     []imageDTO `json:"images"`
	// Set on sells only.
	PnL    *int64   `json:"pnl"`
	PnLPct *float64 `json:"pnlPct"`
}

type holdingDTO struct {
	Symbol        string   `json:"symbol"`
	Quantity      int64    `json:"quantity"`
	Cost          int64    `json:"cost"`
	AvgCost       int64    `json:"avgCost"`
	Last          *int64   `json:"last"`
	Value         *int64   `json:"value"`
	Unrealized    *int64   `json:"unrealized"`
	UnrealizedPct *float64 `json:"unrealizedPct"`
}

type resultDTO struct {
	Symbol string `json:"symbol"`
	Date   string `json:"date"`
	PnL    int64  `json:"pnl"`
}

type statsDTO struct {
	Count   int        `json:"count"`
	Wins    int        `json:"wins"`
	Losses  int        `json:"losses"`
	Total   int64      `json:"total"`
	WinRate *float64   `json:"winRate"`
	Average *int64     `json:"average"`
	AvgWin  *int64     `json:"avgWin"`
	AvgLoss *int64     `json:"avgLoss"`
	Best    *resultDTO `json:"best"`
	Worst   *resultDTO `json:"worst"`
}

type tagDTO struct {
	Tag string `json:"tag"`
	statsDTO
}

type monthDTO struct {
	Month string `json:"month"`
	PnL   int64  `json:"pnl"`
}

type journalDTO struct {
	Trades   []tradeDTO   `json:"trades"`
	Holdings []holdingDTO `json:"holdings"`
	Stats    statsDTO     `json:"stats"`
	ByTag    []tagDTO     `json:"byTag"`
	Monthly  []monthDTO   `json:"monthly"`
	Tags     []string     `json:"tags"`
	Symbols  []string     `json:"symbols"`
}

func toTrade(t domain.Trade) tradeDTO {
	images := make([]imageDTO, len(t.Images))
	for i, m := range t.Images {
		images[i] = imageDTO{ID: m.ID, ContentType: m.ContentType, Size: m.Size}
	}
	return tradeDTO{
		ID: t.ID, Symbol: t.Symbol, Side: t.Side, Date: t.Date.Format(dateLayout), Price: t.Price,
		Quantity: t.Quantity, Fee: t.Fee, Tax: t.Tax, Reason: t.Reason, TakeProfit: t.TakeProfit,
		StopLoss: t.StopLoss, Emotion: t.Emotion, Tags: append([]string{}, t.Tags...), Review: t.Review, Images: images,
	}
}

func toStats(s domain.Stats) statsDTO {
	result := func(c *domain.Closed) *resultDTO {
		if c == nil {
			return nil
		}
		return &resultDTO{Symbol: c.Symbol, Date: c.Date.Format(dateLayout), PnL: c.PnL}
	}
	return statsDTO{Count: s.Count, Wins: s.Wins, Losses: s.Losses, Total: s.Total, WinRate: s.WinRate,
		Average: s.Average, AvgWin: s.AvgWin, AvgLoss: s.AvgLoss, Best: result(s.Best), Worst: result(s.Worst)}
}

func toJournal(j in.Journal) journalDTO {
	d := journalDTO{
		Trades: make([]tradeDTO, len(j.Trades)), Holdings: make([]holdingDTO, len(j.Holdings)),
		Stats: toStats(j.Stats), ByTag: make([]tagDTO, len(j.ByTag)), Monthly: make([]monthDTO, len(j.Monthly)),
		Tags: append([]string{}, j.Tags...), Symbols: append([]string{}, j.Symbols...),
	}
	for i, t := range j.Trades {
		d.Trades[i] = toTrade(t)
		if r, ok := j.Results[t.ID]; ok {
			pnl := r.PnL
			d.Trades[i].PnL, d.Trades[i].PnLPct = &pnl, r.PnLPct
		}
	}
	for i, h := range j.Holdings {
		d.Holdings[i] = holdingDTO{Symbol: h.Symbol, Quantity: h.Quantity, Cost: h.Cost, AvgCost: h.AvgCost(),
			Last: h.Last, Value: h.Value, Unrealized: h.Unrealized, UnrealizedPct: h.UnrealizedPct}
	}
	for i, t := range j.ByTag {
		d.ByTag[i] = tagDTO{Tag: t.Tag, statsDTO: toStats(t.Stats)}
	}
	for i, m := range j.Monthly {
		d.Monthly[i] = monthDTO{Month: m.Month, PnL: m.PnL}
	}
	return d
}

func (h *handler) journal(c *gin.Context) {
	f := domain.Filter{Symbol: c.Query("symbol"), Tag: c.Query("tag")}
	for _, p := range []struct {
		key string
		to  *time.Time
	}{{"from", &f.From}, {"to", &f.To}} {
		if v := c.Query(p.key); v != "" {
			d, err := time.Parse(dateLayout, v)
			if err != nil {
				httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid date")
				return
			}
			*p.to = d
		}
	}
	j, err := h.d.UC.Journal(c.Request.Context(), h.d.UserID(c), f)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toJournal(j))
}

// bind reads a trade from the request body.
func (h *handler) bind(c *gin.Context) (domain.Trade, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64<<10)
	var r tradeRequest
	err := c.ShouldBindJSON(&r)
	var date time.Time
	if err == nil {
		date, err = time.Parse(dateLayout, r.Date)
	}
	if err != nil {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid trade")
		return domain.Trade{}, false
	}
	return domain.Trade{Symbol: r.Symbol, Side: r.Side, Date: date, Price: r.Price, Quantity: r.Quantity, Fee: r.Fee,
		Tax: r.Tax, Reason: r.Reason, TakeProfit: r.TakeProfit, StopLoss: r.StopLoss, Emotion: r.Emotion,
		Tags: r.Tags, Review: r.Review}, true
}

func (h *handler) create(c *gin.Context) {
	t, ok := h.bind(c)
	if !ok {
		return
	}
	saved, err := h.d.UC.Create(c.Request.Context(), h.d.UserID(c), t)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, toTrade(saved))
}

func (h *handler) update(c *gin.Context) {
	t, ok := h.bind(c)
	if !ok {
		return
	}
	saved, err := h.d.UC.Update(c.Request.Context(), h.d.UserID(c), c.Param("id"), t)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toTrade(saved))
}

func (h *handler) remove(c *gin.Context) {
	if err := h.d.UC.Delete(c.Request.Context(), h.d.UserID(c), c.Param("id")); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// multipartOverhead is room for the form's boundaries and headers around the file.
const multipartOverhead = 64 << 10

func (h *handler) addImage(c *gin.Context) {
	_ = http.NewResponseController(c.Writer).SetReadDeadline(time.Now().Add(uploadWindow))
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(uploadWindow + 10*time.Second))
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.d.MaxImageBytes+multipartOverhead)
	file, _, err := c.Request.FormFile("image")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			h.fail(c, domain.ErrImageTooLarge)
			return
		}
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "missing image")
		return
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		h.fail(c, err)
		return
	}
	img, err := h.d.UC.AddImage(c.Request.Context(), h.d.UserID(c), c.Param("id"), data)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, imageDTO{ID: img.ID, ContentType: img.ContentType, Size: img.Size})
}

func (h *handler) image(c *gin.Context) {
	img, data, err := h.d.UC.Image(c.Request.Context(), h.d.UserID(c), c.Param("id"), c.Param("imageId"))
	if err != nil {
		h.fail(c, err)
		return
	}
	// The type was decided from the file's first bytes at upload; never let the browser guess another.
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Length", strconv.Itoa(len(data)))
	c.Data(http.StatusOK, img.ContentType, data)
}

func (h *handler) removeImage(c *gin.Context) {
	if err := h.d.UC.DeleteImage(c.Request.Context(), h.d.UserID(c), c.Param("id"), c.Param("imageId")); err != nil {
		h.fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// limitReview keeps each user to a few reviews per window; each one costs money. A broken limiter lets
// the request through, like httpx.RateLimit.
func (h *handler) limitReview(c *gin.Context) {
	if h.d.RateLimiter == nil || h.d.ReviewRateMax <= 0 {
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 500*time.Millisecond)
	defer cancel()
	ok, err := h.d.RateLimiter.Allow(ctx, "journal-review:user:"+h.d.UserID(c), h.d.ReviewRateMax, h.d.RateWin)
	if err != nil {
		h.d.Log.WarnContext(c.Request.Context(), "rate limiter unavailable", "err", err, "request_id", httpx.RequestIDOf(c))
		return
	}
	if !ok {
		c.Header("Retry-After", strconv.Itoa(int(h.d.RateWin.Seconds())))
		httpx.AbortError(c, http.StatusTooManyRequests, httpx.CodeRateLimited, "too many requests")
	}
}

func (h *handler) review(c *gin.Context) {
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(reviewWindow))
	var body struct {
		Locale string `json:"locale"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<10)
	if err := c.ShouldBindJSON(&body); err != nil || (body.Locale != "vi" && body.Locale != "en") {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "locale must be vi or en")
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), reviewWindow-10*time.Second)
	defer cancel()
	r, err := h.d.UC.Review(ctx, h.d.UserID(c), body.Locale)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"text": r.Text, "model": r.Model, "trades": r.Trades})
}

// csvFile is how an export is named and separated per language: Excel with Vietnamese regional
// settings splits on ';' and would put everything in one column with ','.
var csvFile = map[string]struct {
	name  string
	comma rune
}{"vi": {"nhat-ky-giao-dich.csv", ';'}, "en": {"trading-journal.csv", ','}}

func (h *handler) export(c *gin.Context) {
	f, ok := csvFile[c.Query("locale")]
	if !ok {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "locale must be vi or en")
		return
	}
	trades, err := h.d.UC.Export(c.Request.Context(), h.d.UserID(c))
	if err != nil {
		h.fail(c, err)
		return
	}
	var buf bytes.Buffer
	if err := domain.WriteCSV(&buf, trades, f.comma); err != nil {
		h.fail(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+f.name+`"`)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "text/csv; charset=utf-8", buf.Bytes())
}

func (h *handler) importCSV(c *gin.Context) {
	dry := c.Query("dryRun") == "true"
	if v := c.Query("dryRun"); v != "" && v != "true" && v != "false" {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "dryRun must be true or false")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImportBytes)
	data, err := io.ReadAll(c.Request.Body)
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		httpx.AbortError(c, http.StatusRequestEntityTooLarge, CodeImportUnreadable, "file is larger than 1 MB")
		return
	}
	if err != nil {
		httpx.AbortError(c, http.StatusBadRequest, CodeImportUnreadable, domain.ErrImportUnreadable.Error())
		return
	}
	res, err := h.d.UC.Import(c.Request.Context(), h.d.UserID(c), data, dry)
	if err != nil {
		h.fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"dryRun": dry, "rows": res.Rows, "added": res.Added, "duplicates": res.Duplicates})
}

func (h *handler) fail(c *gin.Context, err error) {
	var rejected *domain.ImportInvalid
	if errors.As(err, &rejected) {
		type rowDTO struct {
			Line int    `json:"line"`
			Code string `json:"code"`
		}
		rows := make([]rowDTO, len(rejected.Rows))
		for i, r := range rejected.Rows {
			rows[i] = rowDTO{r.Line, r.Code}
		}
		c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{
			"error":      gin.H{"code": CodeImportInvalid, "message": "some rows are not valid; nothing was imported"},
			"rows":       rows,
			"errorCount": rejected.Count,
		})
		return
	}
	for _, m := range []struct {
		err    error
		status int
		code   string
	}{
		{domain.ErrImportHeader, http.StatusBadRequest, CodeImportHeader},
		{domain.ErrImportUnreadable, http.StatusBadRequest, CodeImportUnreadable},
		{domain.ErrNotFound, http.StatusNotFound, httpx.CodeNotFound},
		{domain.ErrInvalid, http.StatusBadRequest, httpx.CodeValidation},
		{domain.ErrUnknownSymbol, http.StatusBadRequest, CodeUnknownSymbol},
		{domain.ErrCatalogUnavailable, http.StatusServiceUnavailable, CodeCatalogUnavailable},
		{domain.ErrOversell, http.StatusConflict, CodeOversell},
		{domain.ErrTooManyTrades, http.StatusConflict, CodeTooManyTrades},
		{domain.ErrTooManyImages, http.StatusConflict, CodeTooManyImages},
		{domain.ErrImageType, http.StatusBadRequest, CodeImageType},
		{domain.ErrImageTooLarge, http.StatusRequestEntityTooLarge, CodeImageTooLarge},
		{domain.ErrNothingToReview, http.StatusConflict, CodeNothingToReview},
		{domain.ErrLLMNotConfigured, http.StatusServiceUnavailable, CodeLLMNotConfigured},
		{domain.ErrLLMFailed, http.StatusBadGateway, CodeLLMFailed},
	} {
		if errors.Is(err, m.err) {
			httpx.AbortError(c, m.status, m.code, m.err.Error())
			return
		}
	}
	if errors.Is(err, context.Canceled) {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	h.d.Log.ErrorContext(c.Request.Context(), "journal request failed", "err", err, "request_id", httpx.RequestIDOf(c))
	httpx.AbortError(c, http.StatusInternalServerError, httpx.CodeInternal, "internal error")
}
