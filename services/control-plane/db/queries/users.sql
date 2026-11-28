-- name: GetUserByEmail :one
SELECT * FROM users
WHERE lower(email) = lower(sqlc.arg(email));

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = $1;

-- name: UpdateUserLastLogin :exec
UPDATE users
SET last_login_at = now(), updated_at = now()
WHERE id = $1;

-- name: CreateUserIfMissing :execrows
-- Inserts the user unless the email already exists (case-insensitive). Returns 1 when created, 0 when skipped.
INSERT INTO users (email, name, password_hash)
VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;
