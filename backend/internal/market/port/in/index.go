package in

import (
	"context"

	market "stock-analysis/backend/internal/market/domain"
)

// MarketQuery serves market data to users. It never calls the upstream provider.
type MarketQuery interface {
	Index(ctx context.Context, name string) (market.IndexSnapshot, error)
	Series(ctx context.Context, typ, symbol, resolution string) (market.Series, error)
}
