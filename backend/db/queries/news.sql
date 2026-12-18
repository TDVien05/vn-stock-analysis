-- name: UpsertArticle :exec
INSERT INTO news_articles (symbol, url, title, snippet, source, published_at, date_text)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (symbol, url) DO UPDATE
SET title        = EXCLUDED.title,
    snippet      = EXCLUDED.snippet,
    source       = EXCLUDED.source,
    published_at = COALESCE(EXCLUDED.published_at, news_articles.published_at),
    date_text    = EXCLUDED.date_text,
    last_seen_at = now();

-- name: ArticleContents :many
SELECT url, content FROM news_articles
WHERE symbol = $1 AND url = ANY(@urls::text[]) AND content IS NOT NULL AND content_fetched_at >= @since;

-- name: SaveArticleContent :exec
UPDATE news_articles SET content = $3, content_fetched_at = now()
WHERE symbol = $1 AND url = $2;

-- name: InsertSummary :exec
INSERT INTO news_summaries (symbol, locale, summary, article_urls, model, prompt_version, prompt_tokens, completion_tokens, cost_usd)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- Retention: see news/application/retention.go.

-- name: ClearOldContent :execrows
UPDATE news_articles SET content = NULL, content_fetched_at = NULL
WHERE content IS NOT NULL AND content_fetched_at < @before;

-- name: DeleteOldArticles :execrows
DELETE FROM news_articles WHERE last_seen_at < @before;

-- name: DeleteOldSummaries :execrows
DELETE FROM news_summaries WHERE created_at < @before;
