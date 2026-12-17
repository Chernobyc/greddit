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

-- name: DemoSeedCompleted :one
SELECT EXISTS (SELECT 1 FROM demo_seed_completion);

-- name: DemoDatabasePopulated :one
SELECT populated FROM demo_seed_population;

-- name: RecordDemoSeedCompletion :exec
INSERT INTO demo_seed_completion DEFAULT VALUES;

-- name: CreateDemoUser :one
INSERT INTO users (username, password_hash, recovery_hash) VALUES ($1, $2, $3)
RETURNING id;

-- name: CreateDemoCommunity :exec
INSERT INTO communities (slug, description, creator_id) VALUES ($1, $2, $3);

-- name: GetDemoCommunityID :one
SELECT id FROM communities WHERE slug = $1;

-- name: CreateDemoPostVote :exec
INSERT INTO post_votes (post_id, user_id, value) VALUES ($1, $2, $3);

-- name: CreateDemoCommentVote :exec
INSERT INTO comment_votes (comment_id, user_id, value) VALUES ($1, $2, $3);

-- name: CreateDemoSubscription :exec
INSERT INTO subscriptions (user_id, community_id) VALUES ($1, $2);
