package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Needs a migrated PostgreSQL (TEST_DATABASE_URL). Rows use the symbol ZTEST, are dated in the
// 1990s and are cleaned with a cutoff of 2000, so real news is never touched.
func TestRetentionRemovesOnlyOldRows(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	clean := func() {
		exec(`DELETE FROM news_articles WHERE symbol = 'ZTEST'`)
		exec(`DELETE FROM news_summaries WHERE symbol = 'ZTEST'`)
	}
	clean()
	t.Cleanup(clean)
	exec(`INSERT INTO news_articles (symbol, url, title, content, content_fetched_at, last_seen_at) VALUES
		('ZTEST', 'https://t/gone', 'gone', 'x', '1999-01-01', '1999-01-01'),
		('ZTEST', 'https://t/kept', 'kept', 'x', '1999-01-01', now()),
		('ZTEST', 'https://t/fresh', 'fresh', 'x', now(), now())`)
	exec(`INSERT INTO news_summaries (symbol, locale, summary, article_urls, model, prompt_version, created_at) VALUES
		('ZTEST', 'vi', 'old', '{}', 'm', 'v', '1999-01-01'), ('ZTEST', 'vi', 'new', '{}', 'm', 'v', now())`)

	s := NewStore(pool)
	before := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	for name, run := range map[string]func() (int64, error){
		"articles":  func() (int64, error) { return s.DeleteArticles(ctx, before) },
		"summaries": func() (int64, error) { return s.DeleteSummaries(ctx, before) },
	} {
		if n, err := run(); err != nil || n != 1 {
			t.Fatalf("%s: removed %d, %v", name, n, err)
		}
	}
	if n, err := s.ClearContent(ctx, before); err != nil || n != 1 {
		t.Fatalf("content: cleared %d, %v", n, err)
	}
	var kept, withText int
	if err := pool.QueryRow(ctx, `SELECT count(*), count(content) FROM news_articles WHERE symbol = 'ZTEST'`).Scan(&kept, &withText); err != nil {
		t.Fatal(err)
	}
	if kept != 2 || withText != 1 {
		t.Fatalf("kept %d articles, %d with text", kept, withText)
	}
}
