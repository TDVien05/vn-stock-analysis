package in

import (
	"context"

	market "stock-analysis/backend/internal/market/domain"
)

// MarketStatusQuery tells whether the market is open. It never calls the upstream provider.
type MarketStatusQuery interface {
	Status(ctx context.Context) (market.MarketStatus, error)
}
