package out

import (
	"context"
	market "stock-analysis/backend/internal/market/domain"
	"time"
)

// CatalogCache holds the full symbol listing for search.
type CatalogCache interface {
	SaveCatalog(ctx context.Context, items []market.Instrument, ttl time.Duration) error
	// GetCatalog returns market.ErrNoData before the worker has stored a listing.
	GetCatalog(ctx context.Context) ([]market.Instrument, error)
}
