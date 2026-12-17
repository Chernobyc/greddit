-- name: LockUsernames :exec
SELECT pg_advisory_xact_lock(hashtext('greddit:usernames'));

-- name: CreateUser :execrows
INSERT INTO users (username, password_hash, recovery_hash)
SELECT sqlc.arg(username)::text, sqlc.arg(password_hash), sqlc.arg(recovery_hash)
WHERE NOT EXISTS (SELECT 1 FROM retired_usernames WHERE username = sqlc.arg(username))
ON CONFLICT (username) DO NOTHING;

-- name: GetUserByUsername :one
SELECT id, username, password_hash, recovery_hash FROM users WHERE username = $1;

-- name: GetPublicUser :one
SELECT id, username FROM users WHERE username = $1;

-- name: LockAccount :one
SELECT id, username, password_hash, recovery_hash FROM users WHERE id = $1 FOR UPDATE;

-- name: UpdateCredentials :exec
UPDATE users SET password_hash = $2, recovery_hash = $3 WHERE id = $1;

-- name: RenameUser :execrows
UPDATE users SET username = $2
WHERE users.id = $1
  AND NOT EXISTS (SELECT 1 FROM retired_usernames WHERE username = $2)
  AND NOT EXISTS (SELECT 1 FROM users AS existing WHERE existing.username = $2);

-- name: RetireUsername :exec
INSERT INTO retired_usernames (username, account_deleted) VALUES ($1, $2);

-- name: IsDeletedProfile :one
SELECT EXISTS (SELECT 1 FROM retired_usernames WHERE username = $1 AND account_deleted);

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;
