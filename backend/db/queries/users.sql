-- name: GetUserByEmail :one
SELECT id, email, password_hash, full_name, role, created_at, updated_at, password_changed_at
FROM users
WHERE lower(email) = lower(sqlc.arg(email));

-- name: GetUserByID :one
SELECT id, email, password_hash, full_name, role, created_at, updated_at, password_changed_at
FROM users
WHERE id = $1;

-- name: CreateUser :one
INSERT INTO users (email, password_hash, full_name, role)
VALUES ($1, $2, $3, $4)
RETURNING id, email, password_hash, full_name, role, created_at, updated_at, password_changed_at;

-- name: UpdatePassword :execrows
UPDATE users SET password_hash = $2, password_changed_at = $3, updated_at = now() WHERE id = $1;

-- name: UpdateFullName :one
UPDATE users SET full_name = $2, updated_at = now() WHERE id = $1
RETURNING id, email, password_hash, full_name, role, created_at, updated_at, password_changed_at;
