// Package in holds the watchlist use cases the HTTP adapter calls.
package in

import (
	"context"

	"stock-analysis/backend/internal/watchlist/domain"
)

// UseCase manages the watchlists of one user. Every method takes the caller's userID and can only
// see that user's lists; a list that is not theirs is domain.ErrNotFound.
type UseCase interface {
	List(ctx context.Context, userID string) ([]domain.Watchlist, error)
	Create(ctx context.Context, userID, name string) (domain.Watchlist, error)
	Rename(ctx context.Context, userID, id, name string) (domain.Watchlist, error)
	Delete(ctx context.Context, userID, id string) error
	AddSymbol(ctx context.Context, userID, id, symbol string) (domain.Watchlist, error)
	RemoveSymbol(ctx context.Context, userID, id, symbol string) (domain.Watchlist, error)
}
