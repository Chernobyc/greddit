-- name: CreateComment :one
-- Lock the post before the parent comment to match the order of cascading deletes.
WITH locked_post AS MATERIALIZED (
    SELECT posts.id
    FROM posts
    WHERE posts.id = sqlc.arg(post_id)
    FOR KEY SHARE
)
INSERT INTO comments (post_id, author_id, parent_id, body)
SELECT locked_post.id, sqlc.arg(author_id), sqlc.narg(parent_id)::bigint, sqlc.arg(body)
FROM locked_post
WHERE sqlc.narg(parent_id)::bigint IS NULL OR EXISTS (
    SELECT 1
    FROM comments AS parent
    WHERE parent.post_id = locked_post.id
      AND parent.id = sqlc.narg(parent_id)
      AND parent.parent_id IS NULL
    FOR KEY SHARE
)
RETURNING id;

-- name: ListComments :many
SELECT comments.id, comments.author_id, comments.parent_id, comments.body, comments.created_at,
       COALESCE(users.username, '')::text AS author, votes.score, votes.viewer_vote
FROM comments
LEFT JOIN users ON users.id = comments.author_id
CROSS JOIN LATERAL (
    SELECT COALESCE(SUM(comment_votes.value), 0)::bigint AS score,
           COALESCE(MAX(comment_votes.value) FILTER (WHERE comment_votes.user_id = sqlc.arg(viewer_id)), 0)::smallint AS viewer_vote
    FROM comment_votes
    WHERE comment_votes.comment_id = comments.id
) AS votes
WHERE comments.post_id = sqlc.arg(post_id)
ORDER BY comments.created_at, comments.id;

-- name: GetComment :one
SELECT post_id, COALESCE(author_id, 0)::bigint AS author_id, body FROM comments WHERE id = $1;

-- name: UpdateComment :one
UPDATE comments SET body = $3, updated_at = now()
WHERE id = $1 AND author_id = $2
RETURNING post_id;

-- name: DeleteComment :one
DELETE FROM comments
WHERE id = $1 AND author_id = $2
RETURNING post_id;
