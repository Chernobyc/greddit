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
       users.username AS author
FROM comments
JOIN users ON users.id = comments.author_id
WHERE comments.post_id = sqlc.arg(post_id)
ORDER BY comments.created_at, comments.id;
