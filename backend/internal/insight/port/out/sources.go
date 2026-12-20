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
	// Insert stores r. When the user already saved the reading with this token, it returns that copy.
	Insert(ctx context.Context, r domain.SavedReading, token string) (domain.SavedReading, error)
	Count(ctx context.Context, userID string) (int, error)
	List(ctx context.Context, userID, symbol string) ([]domain.SavedReading, error)
	Get(ctx context.Context, userID, id string) (domain.SavedReading, error)
	Delete(ctx context.Context, userID, id string) error
}

// Cache keeps generated readings.
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}
