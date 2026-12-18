// Package out declares what the news use cases need from the outside world.
package out

import (
	"context"
	"time"

	"stock-analysis/backend/internal/news/domain"
)

// SearchQuery is one news search. Location and language target Vietnamese news.
type SearchQuery struct {
	Query          string
	Purpose        string
	Domains        []string // only these sites, empty for any
	RecencyMinutes int
	Location       string
	Language       string
}

// Searcher finds articles (TinySearch). Errors are domain.ErrNotConfigured, ErrQuota, ErrBusy or wrap
// ErrSourceFailed.
type Searcher interface {
	Configured() bool
	Search(ctx context.Context, q SearchQuery) ([]domain.Article, error)
}

// Page is the text of one fetched URL.
type Page struct {
	URL  string
	Text string
}

// Fetcher reads pages (TinyFetch), at most 10 URLs per call. A URL that fails is left out of the
// result; only a failure of the whole call is an error (same errors as Searcher).
type Fetcher interface {
	Fetch(ctx context.Context, urls []string) ([]Page, error)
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

// AdviceGuard reports whether a text gives buy/sell advice or trade prices: the index of the rule that
// matched, or -1. Bootstrap backs it with the insight feature's guard so both use the same rules.
type AdviceGuard func(text string) int

// SymbolDirectory checks a symbol against the listing and gives the company name to search with.
// A symbol that is not listed is domain.ErrUnknownSymbol; a listing not loaded yet is ErrCatalogDown.
type SymbolDirectory interface {
	Name(ctx context.Context, symbol string) (string, error)
}

// SummaryRecord is what is kept of each generated summary, for cost tracking and reuse.
type SummaryRecord struct {
	Symbol           string
	Locale           string
	Text             string
	URLs             []string
	Model            string
	PromptVersion    string
	PromptTokens     int
	CompletionTokens int
	CostUSD          float64
}

// Store keeps articles and summaries in PostgreSQL. Page content is stored for the summary (and later
// RAG) and never leaves the backend.
type Store interface {
	SaveArticles(ctx context.Context, symbol string, list []domain.Article) error
	// Contents returns the stored text of the given URLs that were read since `since`, by URL.
	Contents(ctx context.Context, symbol string, urls []string, since time.Time) (map[string]string, error)
	SaveContent(ctx context.Context, symbol, url, text string) error
	SaveSummary(ctx context.Context, r SummaryRecord) error
}

// Cache keeps digests and summaries for a while.
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
}

// Retention removes stored news that is too old. Every method affects only what is older than
// `before` and returns how many rows it changed.
type Retention interface {
	// ClearContent drops the page text read before `before`; the article stays.
	ClearContent(ctx context.Context, before time.Time) (int64, error)
	// DeleteArticles removes articles no search has returned since `before`.
	DeleteArticles(ctx context.Context, before time.Time) (int64, error)
	// DeleteSummaries removes summaries generated before `before`.
	DeleteSummaries(ctx context.Context, before time.Time) (int64, error)
}
