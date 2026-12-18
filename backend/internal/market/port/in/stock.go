package in

import (
	"context"

	market "stock-analysis/backend/internal/market/domain"
)

// StockQuery serves tracked symbols to users. It never calls the upstream provider.
type StockQuery interface {
	// Tracked lists the tracked symbols with whatever is cached for each.
	Tracked(ctx context.Context) ([]market.StockView, error)
	// Stock returns one tracked symbol, market.ErrNotTracked when it is not in the tracked list,
	// or market.ErrNoData when the worker has not cached anything yet.
	Stock(ctx context.Context, symbol string) (market.StockView, error)
}
