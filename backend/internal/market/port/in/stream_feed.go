package in

import (
	"context"

	market "stock-analysis/backend/internal/market/domain"
)

// MarketFeed streams realtime market updates to users (read-only; never touches the upstream provider).
type MarketFeed interface {
	Subscribe(ctx context.Context) (<-chan market.Event, error)
}
