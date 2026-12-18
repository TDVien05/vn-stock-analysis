package in

import (
	"context"
	"time"

	market "stock-analysis/backend/internal/market/domain"
)

// CorporateQuery serves upcoming corporate events to users. It never calls the upstream provider.
type CorporateQuery interface {
	// Events returns the upcoming events of one symbol (ascending by ex-date) and when they were fetched,
	// or market.ErrNoData when the worker has stored nothing yet.
	Events(ctx context.Context, symbol string) ([]market.CorporateAction, time.Time, error)
}
