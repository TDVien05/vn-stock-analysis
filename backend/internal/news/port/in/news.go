// Package in declares the news use cases adapters may call.
package in

import (
	"context"

	"stock-analysis/backend/internal/news/domain"
)

// News finds recent articles about a symbol and summarizes them.
type News interface {
	// Articles returns the recent articles of a symbol, from the cache when it is fresh, otherwise from
	// one web search. It never reads the pages.
	Articles(ctx context.Context, symbol string) (domain.Digest, error)
	// Summarize reads the top articles and has the chat model summarize them in locale (vi or en).
	// It gives no advice: an answer that still does after one retry is domain.ErrAdvice.
	Summarize(ctx context.Context, symbol, locale string) (domain.Summary, error)
}
