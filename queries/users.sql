-- name: CreateUser :execrows
INSERT INTO users (username, password_hash) VALUES ($1, $2)
ON CONFLICT (username) DO NOTHING;
