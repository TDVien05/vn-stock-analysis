package http

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/platform/httpx"
)

// CatalogHandler serves the full symbol listing from the cache. Public.
type CatalogHandler struct {
	q   in.CatalogQuery
	log *slog.Logger
}

// NewCatalogHandler builds the handler.
func NewCatalogHandler(q in.CatalogQuery, log *slog.Logger) *CatalogHandler {
	return &CatalogHandler{q: q, log: log}
}

type catalogItemDTO struct {
	Symbol          string   `json:"symbol"`
	Name            string   `json:"name"`
	ShortName       string   `json:"shortName"`
	MarketID        string   `json:"marketId"`
	SecurityGroupID string   `json:"securityGroupId"`
	Indices         []string `json:"indices"`
}

var (
	allowedMarkets = map[string]bool{"STO": true, "STX": true, "UPX": true}
	allowedGroups  = map[string]bool{"ST": true, "EF": true}
)

// Search handles GET /market/catalog?q=&marketId=&groupId=&index=&page=&pageSize=.
func (h *CatalogHandler) Search(c *gin.Context) {
	f := market.CatalogFilter{
		Query:    strings.TrimSpace(c.Query("q")),
		MarketID: strings.ToUpper(c.Query("marketId")),
		GroupID:  strings.ToUpper(c.Query("groupId")),
		Index:    strings.ToUpper(c.Query("index")),
	}
	if len([]rune(f.Query)) > 60 || (f.MarketID != "" && !allowedMarkets[f.MarketID]) ||
		(f.GroupID != "" && !allowedGroups[f.GroupID]) || (f.Index != "" && !market.ValidSymbol(f.Index)) {
		httpx.AbortError(c, http.StatusBadRequest, httpx.CodeValidation, "invalid filter")
		return
	}
	f.Page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	f.PageSize, _ = strconv.Atoi(c.DefaultQuery("pageSize", "50"))

	page, err := h.q.Search(c.Request.Context(), f)
	switch {
	case err == nil:
	case isNoData(err):
		httpx.AbortError(c, http.StatusNotFound, CodeNoData, "symbol list is not loaded yet")
		return
	default:
		h.log.ErrorContext(c.Request.Context(), "catalog search failed", "err", err, "request_id", httpx.RequestIDOf(c))
		httpx.AbortError(c, http.StatusInternalServerError, httpx.CodeInternal, "internal error")
		return
	}
	items := make([]catalogItemDTO, len(page.Items))
	for i, it := range page.Items {
		items[i] = catalogItemDTO{Symbol: it.Symbol, Name: it.Name, ShortName: it.ShortName, MarketID: it.MarketID,
			SecurityGroupID: it.SecurityGroupID, Indices: append([]string{}, it.Indices...)}
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, gin.H{"items": items, "total": page.Total, "page": page.Page, "pageSize": page.PageSize})
}
