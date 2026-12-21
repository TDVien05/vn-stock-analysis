package http

import (
	"errors"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

// BoardHandler serves the market board from the cache. Public.
type BoardHandler struct {
	q   in.BoardQuery
	log *slog.Logger
}

// NewBoardHandler builds the handler.
func NewBoardHandler(q in.BoardQuery, log *slog.Logger) *BoardHandler {
	return &BoardHandler{q: q, log: log}
}

type boardRowDTO struct {
	Symbol     string   `json:"symbol"`
	Name       string   `json:"name"`
	MarketID   string   `json:"marketId"`
	GroupID    string   `json:"groupId"`
	Indices    []string `json:"indices"`
	Day        string   `json:"day"`
	Price      *float64 `json:"price"`
	Reference  *float64 `json:"reference"`
	Ceiling    *float64 `json:"ceiling"`
	Floor      *float64 `json:"floor"`
	Change     *float64 `json:"change"`
	ChangePct  *float64 `json:"changePct"`
	Volume     *int64   `json:"volume"`
	AvgValue20 *float64 `json:"avgValue20"`
	Live       bool     `json:"live"`
	Sector     *string  `json:"sector"`
	MarketCap  *float64 `json:"marketCap"`
}

// number reads an optional finite query number; ok=false when it is present but invalid.
func number(c *gin.Context, name string) (*float64, bool) {
	s := strings.TrimSpace(c.Query(name))
	if s == "" {
		return nil, true
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return nil, false
	}
	return &v, true
}

// Board handles GET /market/board.
func (h *BoardHandler) Board(c *gin.Context) {
	f := market.BoardFilter{
		CatalogFilter: market.CatalogFilter{
			Query:    strings.TrimSpace(c.Query("q")),
			MarketID: strings.ToUpper(c.Query("marketId")),
			GroupID:  strings.ToUpper(c.Query("groupId")),
			Index:    strings.ToUpper(c.Query("index")),
		},
		Sector: strings.TrimSpace(c.Query("sector")),
		Sort:   strings.ToLower(c.Query("sort")),
	}
	ok := true
	for name, dst := range map[string]**float64{"minPrice": &f.MinPrice, "maxPrice": &f.MaxPrice, "minChange": &f.MinChange,
		"maxChange": &f.MaxChange, "minVolume": &f.MinVolume, "minValue": &f.MinValue, "minCap": &f.MinCap, "maxCap": &f.MaxCap} {
		var good bool
		*dst, good = number(c, name)
		ok = ok && good
	}
	switch strings.ToLower(c.Query("dir")) {
	case "", "asc":
	case "desc":
		f.Desc = true
	default:
		ok = false
	}
	var err1, err2 error
	f.Page, err1 = intParam(c, "page", 1)
	f.PageSize, err2 = intParam(c, "pageSize", 50)
	if !ok || err1 != nil || err2 != nil || f.Page < 1 || f.PageSize < 1 || f.Validate() != nil {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid filter")
		return
	}

	page, err := h.q.Board(c.Request.Context(), f)
	switch {
	case err == nil:
	case isNoData(err):
		httpx.AbortError(c, http.StatusNotFound, CodeNoData, "symbol list is not loaded yet")
		return
	default:
		h.log.ErrorContext(c.Request.Context(), "board query failed", "err", err, "request_id", httpx.RequestIDOf(c))
		httpx.AbortError(c, http.StatusInternalServerError, httpx.CodeInternal, "internal error")
		return
	}
	items := make([]boardRowDTO, len(page.Items))
	for i, r := range page.Items {
		items[i] = boardRowDTO{Symbol: r.Symbol, Name: r.Name, MarketID: r.MarketID, GroupID: r.GroupID, Indices: r.Indices,
			Day: r.Day, Price: r.Price, Reference: r.Reference, Ceiling: r.Ceiling, Floor: r.Floor, Change: r.Change,
			ChangePct: r.ChangePct, Volume: r.Volume, AvgValue20: r.AvgValue20, Live: r.Live, Sector: r.Sector, MarketCap: r.MarketCap}
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"items": items, "total": page.Total, "page": page.Page, "pageSize": page.PageSize,
		"coverage": gin.H{"withData": page.WithData, "listed": page.Listed}})
}

func intParam(c *gin.Context, name string, def int) (int, error) {
	s := c.Query(name)
	if s == "" {
		return def, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, errors.New("not an integer")
	}
	return n, nil
}
