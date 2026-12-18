-- name: LockPaper :exec
SELECT pg_advisory_xact_lock(hashtext('paper:' || sqlc.arg(user_id)::text));

-- name: GetPaperAccount :one
SELECT * FROM paper_accounts WHERE user_id = $1;

-- name: OpenPaperAccount :exec
INSERT INTO paper_accounts (user_id, initial_cash) VALUES ($1, $2) ON CONFLICT (user_id) DO NOTHING;

-- name: DeletePaperAccount :exec
DELETE FROM paper_accounts WHERE user_id = $1;

-- name: ListPaperFills :many
SELECT * FROM paper_fills WHERE user_id = $1 ORDER BY filled_at, id;

-- name: InsertPaperFill :one
INSERT INTO paper_fills (user_id, symbol, side, quantity, price, fee, tax, filled_at, sellable_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;
