package in

import (
	"context"

	market "stock-analysis/backend/internal/market/domain"
)

// CompanyQuery serves the imported company profiles. Never calls the upstream provider.
type CompanyQuery interface {
	// Get returns market.ErrNoData when the symbol has no profile.
	Get(ctx context.Context, symbol string) (market.Company, error)
	// Sectors counts the symbols per sector, biggest first.
	Sectors(ctx context.Context) ([]market.SectorCount, error)
	// Summaries returns the sector and share count of every symbol that has a profile.
	Summaries(ctx context.Context) (map[string]market.CompanySummary, error)
}

// CompanyImportResult says how many profiles a file holds (and, unless it was a dry run, replaced).
type CompanyImportResult struct{ Rows int }

// CompanyImport loads profiles from a CSV an admin uploads. The caller must already have checked the
// admin role. A file with any bad row writes nothing (*market.CompanyImportInvalid).
type CompanyImport interface {
	Import(ctx context.Context, userID string, data []byte, dryRun bool) (CompanyImportResult, error)
}
