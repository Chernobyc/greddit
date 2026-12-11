-- name: LockDemoSeed :exec
SELECT pg_advisory_xact_lock(hashtext('greddit:demo-seed'));

-- name: CreateDemoPost :one
INSERT INTO posts (community_id, author_id, title, body, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $5)
RETURNING id;

-- name: CreateDemoComment :one
INSERT INTO comments (post_id, author_id, parent_id, body, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $5)
RETURNING id;
