-- name: SetPostVote :exec
INSERT INTO post_votes (post_id, user_id, value)
SELECT posts.id, sqlc.arg(user_id), sqlc.arg(value)
FROM posts
WHERE posts.id = sqlc.arg(post_id)
FOR KEY SHARE
ON CONFLICT (post_id, user_id) DO UPDATE SET value = EXCLUDED.value;

-- name: DeletePostVote :exec
DELETE FROM post_votes WHERE post_id = $1 AND user_id = $2;

-- name: GetPostVote :one
SELECT COALESCE(SUM(post_votes.value), 0)::bigint AS score,
       COALESCE(MAX(post_votes.value) FILTER (WHERE post_votes.user_id = sqlc.arg(viewer_id)), 0)::smallint AS viewer_vote
FROM posts
LEFT JOIN post_votes ON post_votes.post_id = posts.id
WHERE posts.id = sqlc.arg(post_id)
GROUP BY posts.id;
