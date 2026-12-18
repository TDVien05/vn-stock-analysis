package in

import (
	"context"

	market "stock-analysis/backend/internal/market/domain"
)

// BoardQuery serves the market board: the whole listing with price, change, volume and traded value.
// It never calls the upstream provider. The filter must be valid (BoardFilter.Validate).
type BoardQuery interface {
	Board(ctx context.Context, f market.BoardFilter) (market.BoardPage, error)
}
