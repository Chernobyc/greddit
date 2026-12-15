-- name: CreateCommunity :execrows
INSERT INTO communities (slug, description, creator_id) VALUES ($1, $2, $3)
ON CONFLICT (slug) DO NOTHING;

-- name: ListCommunities :many
SELECT slug, description FROM communities ORDER BY slug;

-- name: GetCommunity :one
SELECT communities.id, communities.slug, communities.description, users.username AS creator
FROM communities
JOIN users ON users.id = communities.creator_id
WHERE communities.slug = $1;
