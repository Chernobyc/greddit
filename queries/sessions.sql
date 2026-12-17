-- name: CreateSession :exec
WITH previous_session AS (
    DELETE FROM sessions
    WHERE sessions.token_hash = sqlc.narg(previous_token_hash)::bytea
)
INSERT INTO sessions (token_hash, user_id, expires_at) VALUES ($1, $2, $3);

-- name: GetSessionUser :one
UPDATE sessions SET last_active_at = GREATEST(sessions.last_active_at, statement_timestamp())
FROM users
WHERE sessions.token_hash = $1 AND sessions.user_id = users.id
  AND sessions.expires_at > statement_timestamp()
  AND sessions.last_active_at > statement_timestamp() - interval '25 hours'
RETURNING users.id, users.username;

-- name: IsActiveSession :one
SELECT EXISTS (
    SELECT 1 FROM sessions WHERE token_hash = $1 AND user_id = $2
      AND expires_at > statement_timestamp()
      AND last_active_at > statement_timestamp() - interval '25 hours'
);

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteUserSessions :exec
DELETE FROM sessions WHERE user_id = $1;
