package http

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"stock-analysis/backend/internal/market/port/in"
)

// Deps is what the market routes need. A nil use case leaves its routes off.
type Deps struct {
	Log     *slog.Logger
	Market  in.MarketQuery
	Feed    in.MarketFeed
	Stocks  in.StockQuery
	Catalog in.CatalogQuery
	// Board is the market board (optional).
	Board in.BoardQuery
	// Streaming lists symbols with realtime data (optional).
	Streaming in.StreamingQuery
	// Status says whether the market is open (optional).
	Status in.MarketStatusQuery
	// Corporate serves upcoming dividend and meeting events per symbol (optional).
	Corporate in.CorporateQuery
	// Company serves the imported company profiles (optional).
	Company in.CompanyQuery
	// CompanyImport and the admin middlewares turn on the admin routes /admin/market/company/* (all three needed).
	CompanyImport in.CompanyImport
	Auth          gin.HandlerFunc // checks the access token
	Admin         gin.HandlerFunc // after Auth: only admins
	UserID        func(*gin.Context) string
}

// Routes registers /market on the API group.
func Routes(v1 *gin.RouterGroup, d Deps) {
	if d.Market == nil {
		return
	}
	marketH := NewMarketHandler(d.Market, d.Log)
	m := v1.Group("/market")
	m.GET("/indices/:name", marketH.Index)
	m.GET("/ohlc", marketH.OHLC)
	if d.Stocks != nil {
		stockH := NewStockHandler(d.Stocks, d.Log)
		m.GET("/stocks", stockH.List)
		m.GET("/stocks/:symbol", stockH.Get)
	}
	if d.Corporate != nil {
		m.GET("/stocks/:symbol/events", NewCorporateHandler(d.Corporate, d.Log).Events)
	}
	if d.Company != nil {
		ch := NewCompanyHandler(d.Company, d.CompanyImport, d.UserID, d.Log)
		m.GET("/stocks/:symbol/company", ch.Get)
		m.GET("/sectors", ch.Sectors)
		if d.CompanyImport != nil && d.Auth != nil && d.Admin != nil && d.UserID != nil {
			a := v1.Group("/admin/market/company", d.Auth, d.Admin)
			a.GET("/template", ch.Template)
			a.POST("/import", ch.Import)
		}
	}
	if d.Catalog != nil {
		m.GET("/catalog", NewCatalogHandler(d.Catalog, d.Log).Search)
	}
	if d.Board != nil {
		m.GET("/board", NewBoardHandler(d.Board, d.Log).Board)
	}
	if d.Status != nil {
		m.GET("/status", NewCalendarHandler(d.Status, d.Log).Status)
	}
	if d.Streaming != nil {
		m.GET("/streaming", NewStreamingHandler(d.Streaming, d.Log).List)
	}
	if d.Feed != nil {
		m.GET("/stream", NewMarketStreamHandler(d.Feed).Stream)
	}
}
