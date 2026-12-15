-- name: CreateUser :execrows
INSERT INTO users (username, password_hash) VALUES ($1, $2)
ON CONFLICT (username) DO NOTHING;

-- name: GetUserByUsername :one
SELECT id, password_hash FROM users WHERE username = $1;

-- name: GetPublicUser :one
SELECT id, username FROM users WHERE username = $1;
