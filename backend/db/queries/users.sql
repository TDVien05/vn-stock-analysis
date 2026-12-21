-- name: GetUserByEmail :one
SELECT id, email, password_hash, full_name, role, created_at, updated_at, password_changed_at, google_sub, email_verified_at
FROM users
WHERE lower(email) = lower(sqlc.arg(email));

-- name: GetUserByID :one
SELECT id, email, password_hash, full_name, role, created_at, updated_at, password_changed_at, google_sub, email_verified_at
FROM users
WHERE id = $1;

-- name: GetUserByGoogleSub :one
SELECT id, email, password_hash, full_name, role, created_at, updated_at, password_changed_at, google_sub, email_verified_at
FROM users
WHERE google_sub = $1;

-- name: CreateUser :one
INSERT INTO users (email, password_hash, full_name, role, email_verified_at, google_sub)
VALUES ($1, $2, $3, $4, sqlc.narg(email_verified_at), sqlc.narg(google_sub))
RETURNING id, email, password_hash, full_name, role, created_at, updated_at, password_changed_at, google_sub, email_verified_at;

-- name: UpdatePassword :execrows
UPDATE users SET password_hash = $2, password_changed_at = $3, updated_at = now() WHERE id = $1;

-- name: MarkEmailVerified :execrows
UPDATE users SET email_verified_at = COALESCE(email_verified_at, $2), updated_at = now() WHERE id = $1;

-- Links a Google account in one step. An email nobody has proven yet may have been registered in
-- advance by someone else, so that account loses its password and every older session (password_changed_at).
-- Guarded by google_sub IS NULL: zero rows means the account is already linked (or gone).
-- name: LinkGoogle :one
UPDATE users SET
  google_sub = $2,
  password_hash = CASE WHEN email_verified_at IS NULL THEN '' ELSE password_hash END,
  password_changed_at = CASE WHEN email_verified_at IS NULL THEN $3 ELSE password_changed_at END,
  email_verified_at = COALESCE(email_verified_at, $3),
  updated_at = now()
WHERE id = $1 AND google_sub IS NULL
RETURNING id, email, password_hash, full_name, role, created_at, updated_at, password_changed_at, google_sub, email_verified_at;

-- name: UpdateFullName :one
UPDATE users SET full_name = $2, updated_at = now() WHERE id = $1
RETURNING id, email, password_hash, full_name, role, created_at, updated_at, password_changed_at, google_sub, email_verified_at;
