package out

import (
	"context"
	"time"

	market "stock-analysis/backend/internal/market/domain"
)

// CorporateSource is the upstream list of upcoming corporate events (DNSE today). Only the worker calls it.
type CorporateSource interface {
	CorporateActions(ctx context.Context) ([]market.CorporateAction, error)
}

// CorporateStore keeps the events for the API to read (cache only, no upstream calls).
type CorporateStore interface {
	// SaveCorporate replaces the stored snapshot.
	SaveCorporate(ctx context.Context, s market.CorporateSnapshot, ttl time.Duration) error
	// GetCorporate returns market.ErrNoData before the worker has stored one.
	GetCorporate(ctx context.Context) (market.CorporateSnapshot, error)
}
