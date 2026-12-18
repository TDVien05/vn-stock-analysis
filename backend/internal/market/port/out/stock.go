package out

import (
	"context"
	"time"

	market "stock-analysis/backend/internal/market/domain"
)

// StockSource is the upstream provider for single-symbol data. Only the worker calls it.
// Every method returns market.ErrNoData when upstream has nothing to give.
type StockSource interface {
	Instrument(ctx context.Context, symbol string) (market.Instrument, error)
	SecDef(ctx context.Context, symbol string) (market.SecDef, error)
	// LatestTrades returns recent matches (newest first) and the intraday summary.
	LatestTrades(ctx context.Context, symbol string) ([]market.Trade, market.TradeStats, error)
	LatestQuote(ctx context.Context, symbol string) (market.Quote, error)
	LatestForeign(ctx context.Context, symbol string) (market.Foreign, error)
	// ListInstruments pages through the listing (page starts at 1). total is DNSE's own count and is
	// not relied on to stop paging.
	ListInstruments(ctx context.Context, marketID, groupID string, page, limit int) (items []market.Instrument, total int, err error)
}

// StockCache keeps per-symbol data for the API to read.
type StockCache interface {
	SaveInstrument(ctx context.Context, v market.Instrument, ttl time.Duration) error
	SaveSecDef(ctx context.Context, v market.SecDef, ttl time.Duration) error
	SaveStats(ctx context.Context, v market.TradeStats, ttl time.Duration) error
	SaveQuote(ctx context.Context, v market.Quote, ttl time.Duration) error
	SaveForeign(ctx context.Context, v market.Foreign, ttl time.Duration) error
	// ReplaceTrades overwrites the recent-trades list (newest first).
	ReplaceTrades(ctx context.Context, symbol string, trades []market.Trade, ttl time.Duration) error
	// AddTrade pushes one trade to the front and keeps at most max entries.
	AddTrade(ctx context.Context, symbol string, t market.Trade, max int, ttl time.Duration) error
	SaveSymbols(ctx context.Context, symbols []string, ttl time.Duration) error
	GetSymbols(ctx context.Context) ([]string, error)
	// GetStock returns market.ErrNoData when nothing is cached for the symbol.
	GetStock(ctx context.Context, symbol string) (market.StockView, error)
}
