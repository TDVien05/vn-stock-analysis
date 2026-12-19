// Package in is the journal's use case interface.
package in

import (
	"context"

	"stock-analysis/backend/internal/journal/domain"
)

// Holding is an open position, valued at the cached market price when there is one.
type Holding struct {
	domain.Position
	Last          *int64
	Value         *int64
	Unrealized    *int64
	UnrealizedPct *float64
}

// TagStats is the result of one strategy tag.
type TagStats struct {
	Tag   string
	Stats domain.Stats
}

// MonthPnL is the realized result of one month ("2026-03").
type MonthPnL struct {
	Month string
	PnL   int64
}

// Journal is the filtered view of a user's journal.
type Journal struct {
	Trades   []domain.Trade           // newest first
	Results  map[string]domain.Closed // by sell trade id
	Holdings []Holding
	Stats    domain.Stats
	ByTag    []TagStats
	Monthly  []MonthPnL
	Tags     []string // every tag used, for the filter
	Symbols  []string // every symbol traded, for the filter
}

// Review is the AI's reading of the user's habits.
type Review struct {
	Text   string
	Model  string
	Trades int // closed trades it was based on
}

// ImportResult counts what a CSV import did (or, for a dry run, would do).
type ImportResult struct {
	Rows       int // data rows in the file
	Added      int
	Duplicates int // rows already in the journal, skipped
}

// UseCase is everything the HTTP layer may do. userID always comes from the access token.
type UseCase interface {
	Journal(ctx context.Context, userID string, f domain.Filter) (Journal, error)
	Create(ctx context.Context, userID string, t domain.Trade) (domain.Trade, error)
	Update(ctx context.Context, userID, id string, t domain.Trade) (domain.Trade, error)
	Delete(ctx context.Context, userID, id string) error
	AddImage(ctx context.Context, userID, tradeID string, data []byte) (domain.Image, error)
	Image(ctx context.Context, userID, tradeID, imageID string) (domain.Image, []byte, error)
	DeleteImage(ctx context.Context, userID, tradeID, imageID string) error
	Review(ctx context.Context, userID, locale string) (Review, error)
	// Export returns every trade, oldest first.
	Export(ctx context.Context, userID string) ([]domain.Trade, error)
	// Import adds the trades of a CSV file, all or nothing. Errors: domain.ErrImportHeader,
	// domain.ErrImportUnreadable, *domain.ImportInvalid, domain.ErrTooManyTrades.
	Import(ctx context.Context, userID string, csv []byte, dryRun bool) (ImportResult, error)
}
