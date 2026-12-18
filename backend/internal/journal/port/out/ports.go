// Package out is what the journal needs from the outside.
package out

import (
	"context"

	"stock-analysis/backend/internal/journal/domain"
)

// Ledger is one user's journal inside a transaction that holds that user's lock, so a check made on the
// ledger still holds when the change is written.
type Ledger interface {
	// Trades returns every trade, without images.
	Trades(ctx context.Context) ([]domain.Trade, error)
	Insert(ctx context.Context, t domain.Trade) (domain.Trade, error)
	// Update and Delete return domain.ErrNotFound for a trade that is missing or not the user's.
	Update(ctx context.Context, t domain.Trade) (domain.Trade, error)
	Delete(ctx context.Context, id string) error
	// AddImage returns domain.ErrNotFound when the trade is not the user's.
	AddImage(ctx context.Context, img domain.Image) (domain.Image, error)
}

// Repository stores trades. Every method is limited to userID.
type Repository interface {
	// Trades returns every trade with its image list, oldest first.
	Trades(ctx context.Context, userID string) ([]domain.Trade, error)
	WithLedger(ctx context.Context, userID string, fn func(Ledger) error) error
	Image(ctx context.Context, userID, tradeID, imageID string) (domain.Image, error)
	DeleteImage(ctx context.Context, userID, tradeID, imageID string) error
}

// Files keeps the image bytes.
type Files interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
}

// Symbols checks tickers against the exchange listing.
type Symbols interface {
	Exists(ctx context.Context, symbol string) (bool, error)
}

// Prices reads the latest matched price from the cache; it never calls the market provider.
type Prices interface {
	// Last is in VND; false when nothing is cached for the symbol.
	Last(ctx context.Context, symbol string) (int64, bool)
}

// Reply is a model answer with what it cost.
type Reply struct {
	Text             string
	Model            string
	PromptTokens     int
	CompletionTokens int
	CostUSD          float64
}

// Chat is the language model.
type Chat interface {
	Configured() bool
	Complete(ctx context.Context, system, user string) (Reply, error)
}

// AdviceGuard returns the index of the first advice rule a text breaks, or -1.
type AdviceGuard func(text string) int
