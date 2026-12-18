package out

import (
	"context"

	market "stock-analysis/backend/internal/market/domain"
)

// EODStore keeps the end-of-day summary of every swept symbol.
type EODStore interface {
	SaveEOD(ctx context.Context, e market.EOD) error
	// GetEODs returns every stored summary by symbol; empty (not an error) before the first sweep.
	GetEODs(ctx context.Context) (map[string]market.EOD, error)
}
