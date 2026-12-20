// Package out declares what the insight use cases need from the outside world.
package out

import (
	"context"
	"time"

	"stock-analysis/backend/internal/insight/domain"
)

// CandleSource gives cached daily candles, oldest first, and when they were fetched. An untracked symbol
// has none (empty History). Bootstrap backs it with the market feature's cache: user requests never reach
// DNSE, but asking for a symbol queues it so the worker tracks it again.
type CandleSource interface {
	Daily(ctx context.Context, symbol string) (domain.History, error)
	// Index is the VN-Index daily history, for the comparison with the index. An empty History means none.
	Index(ctx context.Context) (domain.History, error)
	// Intraday is the 15-minute history of a symbol (cached by the worker), for the same-time volume ratio. An empty History means none.
	Intraday(ctx context.Context, symbol string) (domain.History, error)
}

// MarketClock tells what day and session the market is in, from the cached calendar (never DNSE).
type MarketClock interface {
	Clock(ctx context.Context) (domain.MarketClock, error)
}

// Reply is a chat answer and what it cost.
type Reply struct {
	Text             string
	Model            string
	PromptTokens     int
	CompletionTokens int
	CostUSD          float64
}

// Chat is the chat model (LLM_MODEL_CHAT). Errors are domain.ErrLLMNotConfigured or wrap
// domain.ErrLLMFailed.
type Chat interface {
	Configured() bool
	Complete(ctx context.Context, system, user string) (Reply, error)
}

// SavedStore keeps saved readings. Every method filters by userID; an id that is not the user's (or is
// malformed) is domain.ErrNotFound.
type SavedStore interface {
	// Insert keeps r; when the user already kept the same reading (same generation), it returns that row.
	Insert(ctx context.Context, r domain.SavedReading) (domain.SavedReading, error)
	// Trim removes all but the newest keep readings of the user and returns the chart keys of those removed.
	Trim(ctx context.Context, userID string, keep int) ([]string, error)
	// List returns the user's readings newest first. symbol filters when not empty.
	List(ctx context.Context, userID, symbol string) ([]domain.SavedReading, error)
	Get(ctx context.Context, userID, id string) (domain.SavedReading, error)
	// Delete removes the row and returns its chart key (empty when it had no picture).
	Delete(ctx context.Context, userID, id string) (string, error)
	// SetChart records the picture only if the reading has none; it returns the row either way.
	SetChart(ctx context.Context, userID, id, key, contentType string, at time.Time) (domain.SavedReading, error)
}

// Files keeps the chart pictures (MinIO).
type Files interface {
	Put(ctx context.Context, key string, data []byte, contentType string) error
	Get(ctx context.Context, key string) ([]byte, error)
	Delete(ctx context.Context, key string) error
}

// Cache keeps generated readings.
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}
