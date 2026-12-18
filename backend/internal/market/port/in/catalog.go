package in

import (
	"context"

	market "stock-analysis/backend/internal/market/domain"
)

// CatalogQuery searches the full symbol listing. It never calls the upstream provider.
type CatalogQuery interface {
	Search(ctx context.Context, f market.CatalogFilter) (market.CatalogPage, error)
}
