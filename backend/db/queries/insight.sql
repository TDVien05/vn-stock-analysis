-- Every query takes user_id: another user's row behaves exactly like a missing one.

-- name: InsertInsight :one
-- The no-op update makes a repeat of the same cached reading return the row already kept.
INSERT INTO ai_insights (user_id, symbol, style, margin, locale, text, model, prompt_version, sections, verdict,
                         dropped, data_state, data_session_date, technical, generated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
ON CONFLICT (user_id, symbol, style, margin, locale, generated_at)
DO UPDATE SET generated_at = ai_insights.generated_at
RETURNING *;

-- name: TrimInsights :many
-- Keeps the newest $2 rows of the user and returns the picture keys of the rows removed.
DELETE FROM ai_insights d
WHERE d.user_id = $1 AND d.id IN (
    SELECT i.id FROM ai_insights i WHERE i.user_id = $1 ORDER BY i.created_at DESC, i.id DESC OFFSET $2
)
RETURNING d.chart_key;

-- name: ListInsights :many
SELECT * FROM ai_insights
WHERE user_id = $1 AND (sqlc.arg(symbol)::text = '' OR symbol = sqlc.arg(symbol)::text)
ORDER BY created_at DESC, id DESC;

-- name: GetInsight :one
SELECT * FROM ai_insights WHERE user_id = $1 AND id = $2;

-- name: DeleteInsight :one
DELETE FROM ai_insights WHERE user_id = $1 AND id = $2 RETURNING chart_key;

-- name: SetInsightChart :one
-- Only while the reading has no picture: the first one wins.
UPDATE ai_insights SET chart_key = $3, chart_type = $4, chart_captured_at = $5
WHERE user_id = $1 AND id = $2 AND chart_key IS NULL
RETURNING *;
