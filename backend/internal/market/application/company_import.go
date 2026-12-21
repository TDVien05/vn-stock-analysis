package application

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	market "stock-analysis/backend/internal/market/domain"
	"stock-analysis/backend/internal/market/port/in"
	"stock-analysis/backend/internal/market/port/out"
)

// maxCompanyImportErrors is how many rejected rows an answer lists; the count is always complete.
const maxCompanyImportErrors = 50

// CompanyImporter implements in.CompanyImport.
type CompanyImporter struct {
	store   out.CompanyStore
	cache   out.CompanyCache
	catalog *CatalogService
	log     *slog.Logger
	now     func() time.Time
}

var _ in.CompanyImport = (*CompanyImporter)(nil)

// NewCompanyImporter builds the admin import. Symbols are checked against the listing.
func NewCompanyImporter(store out.CompanyStore, cache out.CompanyCache, catalog *CatalogService, log *slog.Logger) *CompanyImporter {
	return &CompanyImporter{store: store, cache: cache, catalog: catalog, log: log, now: time.Now}
}

// Import replaces the whole profile of every symbol in the file; other symbols are untouched. Nothing is
// written unless every row is fine. dryRun only validates. Cell contents are never logged.
func (s *CompanyImporter) Import(ctx context.Context, userID string, data []byte, dryRun bool) (in.CompanyImportResult, error) {
	start := s.now()
	rows, bad, err := market.ParseCompanyCSV(data)
	if err != nil {
		return in.CompanyImportResult{}, err
	}
	if len(rows) > 0 {
		// Lookup cannot tell "not listed" from "no listing yet", so ask for the listing's state first.
		if _, err := s.catalog.Search(ctx, market.CatalogFilter{PageSize: 1}); err != nil {
			return in.CompanyImportResult{}, market.ErrCatalogUnavailable
		}
	}
	for _, r := range rows {
		if _, err := s.catalog.Lookup(ctx, r.Company.Symbol); errors.Is(err, market.ErrNoData) {
			bad = append(bad, market.CompanyRowError{Line: r.Line, Code: "unknown_symbol"})
		} else if err != nil {
			return in.CompanyImportResult{}, err
		}
	}
	if len(bad) > 0 {
		slices.SortStableFunc(bad, func(a, b market.CompanyRowError) int { return a.Line - b.Line })
		e := &market.CompanyImportInvalid{Count: len(bad), Rows: bad}
		if len(bad) > maxCompanyImportErrors {
			e.Rows = bad[:maxCompanyImportErrors]
		}
		return in.CompanyImportResult{}, e
	}
	res := in.CompanyImportResult{Rows: len(rows)}
	if dryRun {
		return res, nil
	}
	cs := make([]market.Company, len(rows))
	syms := make([]string, len(rows))
	for i, r := range rows {
		cs[i], syms[i] = r.Company, r.Company.Symbol
	}
	if err := s.store.ReplaceMany(ctx, cs, userID, start); err != nil {
		return in.CompanyImportResult{}, err
	}
	if err := s.cache.Invalidate(ctx, syms); err != nil {
		s.log.WarnContext(ctx, "company cache not cleared; it expires within a day", "err", err)
	}
	s.log.InfoContext(ctx, "company profiles imported", "user_id", userID, "rows", len(rows),
		"duration_ms", s.now().Sub(start).Milliseconds())
	return res, nil
}
