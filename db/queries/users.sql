-- name: CreateUser :one
INSERT INTO users (username, password_hash, seed)
VALUES (?, ?, ?)
RETURNING *;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = ? COLLATE NOCASE;

-- name: CompleteLevel :one
UPDATE users
SET completed_levels = completed_levels | sqlc.arg(mask)
WHERE id = sqlc.arg(id)
RETURNING completed_levels;
