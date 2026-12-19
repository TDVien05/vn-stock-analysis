// Package out holds what the screener use cases need from the outside.
package out

import (
	"context"

	"stock-analysis/backend/internal/screener/domain"
)

// Repository stores saved filters. Every method filters by userID.
type Repository interface {
	List(ctx context.Context, userID string) ([]domain.Filter, error)
	Count(ctx context.Context, userID string) (int, error)
	Create(ctx context.Context, f domain.Filter) (domain.Filter, error) // domain.ErrNameTaken
	Delete(ctx context.Context, userID, id string) error                // domain.ErrNotFound
}
