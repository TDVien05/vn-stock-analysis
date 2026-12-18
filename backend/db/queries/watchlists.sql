-- name: ListWatchlists :many
SELECT id, user_id, name, created_at, updated_at
FROM watchlists
WHERE user_id = $1
ORDER BY created_at, id;

-- name: ListWatchlistItems :many
SELECT i.watchlist_id, i.symbol, i.added_at
FROM watchlist_items i
JOIN watchlists w ON w.id = i.watchlist_id
WHERE w.user_id = $1
ORDER BY i.added_at, i.symbol;

-- name: GetWatchlist :one
SELECT id, user_id, name, created_at, updated_at
FROM watchlists
WHERE id = $1 AND user_id = $2;

-- name: CountWatchlists :one
SELECT count(*) FROM watchlists WHERE user_id = $1;

-- name: CreateWatchlist :one
INSERT INTO watchlists (user_id, name)
VALUES ($1, $2)
RETURNING id, user_id, name, created_at, updated_at;

-- name: RenameWatchlist :one
UPDATE watchlists
SET name = $3, updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING id, user_id, name, created_at, updated_at;

-- name: DeleteWatchlist :execrows
DELETE FROM watchlists WHERE id = $1 AND user_id = $2;

-- name: CountWatchlistItems :one
SELECT count(*) FROM watchlist_items WHERE watchlist_id = $1;

-- Adds only when the list belongs to the user; affects 0 rows when it does not (or the symbol is already there).
-- name: AddWatchlistItem :execrows
INSERT INTO watchlist_items (watchlist_id, symbol)
SELECT w.id, sqlc.arg(symbol)::text
FROM watchlists w
WHERE w.id = sqlc.arg(watchlist_id) AND w.user_id = sqlc.arg(user_id)
ON CONFLICT DO NOTHING;

-- name: RemoveWatchlistItem :execrows
DELETE FROM watchlist_items i
USING watchlists w
WHERE i.watchlist_id = w.id AND w.id = $1 AND w.user_id = $2 AND i.symbol = $3;

-- Symbols watched by anyone, with the number of distinct users (feeds the realtime plan).
-- name: WatchedSymbolCounts :many
SELECT i.symbol, count(DISTINCT w.user_id)::int AS watchers
FROM watchlist_items i
JOIN watchlists w ON w.id = i.watchlist_id
GROUP BY i.symbol
ORDER BY i.symbol;
