-- name: UpsertCompany :exec
INSERT INTO company_profiles (symbol, sector, shares_outstanding, leaders, shareholders, imported_by, imported_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (symbol) DO UPDATE SET
    sector = EXCLUDED.sector,
    shares_outstanding = EXCLUDED.shares_outstanding,
    leaders = EXCLUDED.leaders,
    shareholders = EXCLUDED.shareholders,
    imported_by = EXCLUDED.imported_by,
    imported_at = EXCLUDED.imported_at;

-- name: GetCompany :one
SELECT * FROM company_profiles WHERE symbol = $1;

-- name: ListCompanySummaries :many
SELECT symbol, sector, shares_outstanding FROM company_profiles;
