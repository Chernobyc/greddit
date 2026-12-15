-- name: SetCommentVote :exec
INSERT INTO comment_votes (comment_id, user_id, value)
SELECT comments.id, sqlc.arg(user_id), sqlc.arg(value)
FROM comments
WHERE comments.id = sqlc.arg(comment_id)
FOR KEY SHARE
ON CONFLICT (comment_id, user_id) DO UPDATE SET value = EXCLUDED.value;

-- name: DeleteCommentVote :exec
DELETE FROM comment_votes WHERE comment_id = $1 AND user_id = $2;

-- name: GetCommentVote :one
SELECT comments.post_id,
       COALESCE(SUM(comment_votes.value), 0)::bigint AS score,
       COALESCE(MAX(comment_votes.value) FILTER (WHERE comment_votes.user_id = sqlc.arg(viewer_id)), 0)::smallint AS viewer_vote
FROM comments
LEFT JOIN comment_votes ON comment_votes.comment_id = comments.id
WHERE comments.id = sqlc.arg(comment_id)
GROUP BY comments.id;
