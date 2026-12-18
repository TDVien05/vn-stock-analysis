package out

import (
	"context"
	market "stock-analysis/backend/internal/market/domain"
)

// WatchedSource tells the worker which symbols users keep in watchlists. The watchlist feature
// writes them; the worker only reads (a Redis key is the contract, no feature imports another).
type WatchedSource interface {
	Watched(ctx context.Context) ([]market.WatchedSymbol, error)
}
