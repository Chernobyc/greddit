-- name: CreatePost :one
INSERT INTO posts (community_id, author_id, title, body)
SELECT communities.id, sqlc.arg(author_id), sqlc.arg(title), sqlc.arg(body)
FROM communities
WHERE communities.slug = sqlc.arg(community_slug)
RETURNING id;

-- name: GetPost :one
SELECT sqlc.embed(posts), communities.slug AS community_slug, COALESCE(users.username, '')::text AS author
FROM posts
JOIN communities ON communities.id = posts.community_id
LEFT JOIN users ON users.id = posts.author_id
WHERE posts.id = $1;

-- name: ListPosts :many
SELECT posts.id, posts.title, posts.created_at, communities.slug AS community_slug,
       COALESCE(users.username, '')::text AS author, votes.score, votes.viewer_vote,
       (SELECT count(*) FROM comments WHERE comments.post_id = posts.id) AS comment_count
FROM posts
JOIN communities ON communities.id = posts.community_id
LEFT JOIN users ON users.id = posts.author_id
CROSS JOIN LATERAL (
    SELECT COALESCE(SUM(post_votes.value), 0)::bigint AS score,
           COALESCE(MAX(post_votes.value) FILTER (WHERE post_votes.user_id = sqlc.arg(viewer_id)), 0)::smallint AS viewer_vote
    FROM post_votes
    WHERE post_votes.post_id = posts.id
) AS votes
WHERE (sqlc.narg(community_id)::bigint IS NULL OR posts.community_id = sqlc.narg(community_id))
  AND (sqlc.narg(author_id)::bigint IS NULL OR posts.author_id = sqlc.narg(author_id))
  AND (NOT sqlc.arg(subscriptions_only)::boolean OR EXISTS (
      SELECT 1 FROM subscriptions
      WHERE subscriptions.user_id = sqlc.arg(viewer_id) AND subscriptions.community_id = posts.community_id
  ))
ORDER BY CASE WHEN sqlc.arg(sort_by_score)::boolean THEN votes.score END DESC,
         posts.created_at DESC, posts.id DESC
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset)::bigint;

-- name: UpdatePost :execrows
UPDATE posts SET title = $3, body = $4, updated_at = now()
WHERE id = $1 AND author_id = $2;

-- name: DeletePost :execrows
DELETE FROM posts WHERE id = $1 AND author_id = $2;
