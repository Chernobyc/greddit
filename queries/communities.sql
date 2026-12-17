-- name: CreateCommunity :execrows
INSERT INTO communities (slug, description, creator_id) VALUES ($1, $2, $3)
ON CONFLICT (slug) DO NOTHING;

-- name: ListCommunities :many
SELECT slug, description FROM communities ORDER BY slug;

-- name: GetCommunity :one
SELECT communities.id, communities.slug, communities.description, COALESCE(users.username, '')::text AS creator
FROM communities
LEFT JOIN users ON users.id = communities.creator_id
WHERE communities.slug = $1;

-- name: IsSubscribed :one
SELECT EXISTS (
    SELECT 1 FROM subscriptions WHERE user_id = $1 AND community_id = $2
);

-- name: Subscribe :exec
INSERT INTO subscriptions (user_id, community_id) VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: Unsubscribe :exec
DELETE FROM subscriptions WHERE user_id = $1 AND community_id = $2;
