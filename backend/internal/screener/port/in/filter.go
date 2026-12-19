// Package in holds the screener use cases the HTTP adapter calls.
package in

import (
	"context"

	"stock-analysis/backend/internal/screener/domain"
)

// UseCase manages the saved filters of one user. Every method takes the caller's userID and can only
// see that user's data; anything else is domain.ErrNotFound.
type UseCase interface {
	List(ctx context.Context, userID string) ([]domain.Filter, error)
	Create(ctx context.Context, userID, name string, c domain.Criteria) (domain.Filter, error)
	Delete(ctx context.Context, userID, id string) error
}
