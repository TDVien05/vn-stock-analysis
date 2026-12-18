package out

import (
	"context"
	market "stock-analysis/backend/internal/market/domain"
)

// TrackQueue carries "someone is looking at this symbol" from the API to the worker.
type TrackQueue interface {
	// Touch records that a symbol was just requested (or is still being viewed).
	Touch(ctx context.Context, symbol string) error
	Requested(ctx context.Context) ([]market.TrackRequest, error)
	Forget(ctx context.Context, symbols ...string) error
}
