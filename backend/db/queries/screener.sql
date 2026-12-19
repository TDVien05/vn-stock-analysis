-- name: ListScreenerFilters :many
SELECT * FROM screener_filters WHERE user_id = $1 ORDER BY created_at DESC, id;

-- name: CountScreenerFilters :one
SELECT count(*) FROM screener_filters WHERE user_id = $1;

-- name: CreateScreenerFilter :one
INSERT INTO screener_filters (user_id, name, criteria) VALUES ($1, $2, $3)
RETURNING *;

-- name: DeleteScreenerFilter :execrows
DELETE FROM screener_filters WHERE id = $1 AND user_id = $2;
