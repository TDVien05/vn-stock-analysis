// Package postgres stores news articles and summaries on PostgreSQL via sqlc + pgx.
package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"stock-analysis/backend/internal/news/adapter/out/postgres/sqlc"
	"stock-analysis/backend/internal/news/domain"
	"stock-analysis/backend/internal/news/port/out"
)

// Store implements out.Store.
type Store struct {
	pool *pgxpool.Pool
	q    *sqlc.Queries
}

var (
	_ out.Store     = (*Store)(nil)
	_ out.Retention = (*Store)(nil)
)

// NewStore returns the store backed by the pool.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool, q: sqlc.New(pool)} }

// SaveArticles upserts a search result in one transaction.
func (s *Store) SaveArticles(ctx context.Context, symbol string, list []domain.Article) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)
	for _, a := range list {
		if err := q.UpsertArticle(ctx, sqlc.UpsertArticleParams{
			Symbol: symbol, Url: a.URL, Title: a.Title, Snippet: a.Snippet, Source: a.Source,
			PublishedAt: a.PublishedAt, DateText: a.DateText,
		}); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (s *Store) Contents(ctx context.Context, symbol string, urls []string, since time.Time) (map[string]string, error) {
	rows, err := s.q.ArticleContents(ctx, sqlc.ArticleContentsParams{Symbol: symbol, Urls: urls, Since: &since})
	if err != nil {
		return nil, err
	}
	m := make(map[string]string, len(rows))
	for _, r := range rows {
		if r.Content != nil {
			m[r.Url] = *r.Content
		}
	}
	return m, nil
}

func (s *Store) SaveContent(ctx context.Context, symbol, url, text string) error {
	return s.q.SaveArticleContent(ctx, sqlc.SaveArticleContentParams{Symbol: symbol, Url: url, Content: &text})
}

func (s *Store) SaveSummary(ctx context.Context, r out.SummaryRecord) error {
	return s.q.InsertSummary(ctx, sqlc.InsertSummaryParams{
		Symbol: r.Symbol, Locale: r.Locale, Summary: r.Text, ArticleUrls: r.URLs, Model: r.Model,
		PromptVersion: r.PromptVersion, PromptTokens: int32(r.PromptTokens), CompletionTokens: int32(r.CompletionTokens),
		CostUsd: r.CostUSD,
	})
}

func (s *Store) ClearContent(ctx context.Context, before time.Time) (int64, error) {
	return s.q.ClearOldContent(ctx, &before)
}

func (s *Store) DeleteArticles(ctx context.Context, before time.Time) (int64, error) {
	return s.q.DeleteOldArticles(ctx, before)
}

func (s *Store) DeleteSummaries(ctx context.Context, before time.Time) (int64, error) {
	return s.q.DeleteOldSummaries(ctx, before)
}
