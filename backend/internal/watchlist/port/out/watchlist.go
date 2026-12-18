// Package out holds what the watchlist use cases need from the outside.
package out

import (
	"context"

	"stock-analysis/backend/internal/watchlist/domain"
)

// Repository stores watchlists. Every per-user method filters by userID.
type Repository interface {
	List(ctx context.Context, userID string) ([]domain.Watchlist, error)
	Get(ctx context.Context, userID, id string) (domain.Watchlist, error) // domain.ErrNotFound
	Create(ctx context.Context, userID, name string) (domain.Watchlist, error)
	Rename(ctx context.Context, userID, id, name string) (domain.Watchlist, error)
	Delete(ctx context.Context, userID, id string) error
	CountLists(ctx context.Context, userID string) (int, error)
	// AddItem reports whether a row was added (false: list not the user's, or symbol already there).
	AddItem(ctx context.Context, userID, id, symbol string) (bool, error)
	RemoveItem(ctx context.Context, userID, id, symbol string) (bool, error)
	// WatchedCounts covers all users; it only feeds the realtime plan.
	WatchedCounts(ctx context.Context) ([]domain.WatchedCount, error)
}

// SymbolDirectory tells whether a symbol is listed.
type SymbolDirectory interface {
	// Exists returns domain.ErrCatalogUnavailable while the listing is not loaded yet.
	Exists(ctx context.Context, symbol string) (bool, error)
}

// WatchedPublisher hands the watched symbols to the market worker, which gives them realtime data.
type WatchedPublisher interface {
	Publish(ctx context.Context, counts []domain.WatchedCount) error
}
