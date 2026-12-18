-- Every query takes user_id: another user's row behaves exactly like a missing one.

-- name: LockJournal :exec
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(user_id)::text, 5));

-- name: ListTrades :many
SELECT * FROM journal_trades WHERE user_id = $1 ORDER BY trade_date, created_at, id;

-- name: InsertTrade :one
INSERT INTO journal_trades (user_id, symbol, side, trade_date, price, quantity, fee, tax, reason,
                            take_profit, stop_loss, emotion, tags, review)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING *;

-- name: UpdateTrade :one
UPDATE journal_trades
SET symbol = $3, side = $4, trade_date = $5, price = $6, quantity = $7, fee = $8, tax = $9, reason = $10,
    take_profit = $11, stop_loss = $12, emotion = $13, tags = $14, review = $15, updated_at = now()
WHERE id = $1 AND user_id = $2
RETURNING *;

-- name: DeleteTrade :execrows
DELETE FROM journal_trades WHERE id = $1 AND user_id = $2;

-- name: ListImages :many
SELECT i.* FROM journal_images i JOIN journal_trades t ON t.id = i.trade_id
WHERE t.user_id = $1 ORDER BY i.created_at, i.id;

-- name: GetImage :one
SELECT i.* FROM journal_images i JOIN journal_trades t ON t.id = i.trade_id
WHERE t.user_id = $1 AND i.trade_id = $2 AND i.id = $3;

-- name: InsertImage :one
INSERT INTO journal_images (trade_id, object_key, content_type, size_bytes)
SELECT t.id, $3, $4, $5 FROM journal_trades t WHERE t.id = $2 AND t.user_id = $1
RETURNING *;

-- name: DeleteImage :execrows
DELETE FROM journal_images i USING journal_trades t
WHERE t.id = i.trade_id AND t.user_id = $1 AND i.trade_id = $2 AND i.id = $3;
