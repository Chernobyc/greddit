-- name: CreateSession :exec
WITH previous_session AS (
    DELETE FROM sessions WHERE sessions.token_hash = sqlc.narg(previous_token_hash)::bytea
)
INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3);

-- name: GetSessionUser :one
SELECT users.id, users.username
FROM sessions
JOIN users ON users.id = sessions.user_id
WHERE sessions.token_hash = $1 AND sessions.expires_at > now();

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;
