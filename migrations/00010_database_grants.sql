-- +goose Up
CREATE TABLE demo_seed_completion (
    completed boolean PRIMARY KEY DEFAULT true CHECK (completed)
);

-- Expose emptiness without exposing password hashes, recovery hashes or sessions.
CREATE VIEW demo_seed_population AS
SELECT EXISTS (SELECT 1 FROM users)
    OR EXISTS (SELECT 1 FROM communities)
    OR EXISTS (SELECT 1 FROM posts)
    OR EXISTS (SELECT 1 FROM comments)
    OR EXISTS (SELECT 1 FROM retired_usernames) AS populated;

GRANT SELECT, INSERT, DELETE ON users, sessions, posts, comments, subscriptions,
    post_votes, comment_votes TO greddit_app;
GRANT SELECT, INSERT ON communities, retired_usernames TO greddit_app;
GRANT UPDATE (username, password_hash, recovery_hash) ON users TO greddit_app;
GRANT UPDATE (last_active_at) ON sessions TO greddit_app;
GRANT UPDATE (title, body, updated_at) ON posts TO greddit_app;
GRANT UPDATE (body, updated_at) ON comments TO greddit_app;
GRANT UPDATE (value) ON post_votes, comment_votes TO greddit_app;

GRANT SELECT ON demo_seed_population TO greddit_seed;
GRANT SELECT, INSERT ON demo_seed_completion TO greddit_seed;
GRANT SELECT (id, username) ON users TO greddit_seed;
GRANT SELECT (id, slug) ON communities TO greddit_seed;
GRANT SELECT (id) ON posts, comments TO greddit_seed;
GRANT INSERT ON users, communities, posts, comments, subscriptions,
    post_votes, comment_votes TO greddit_seed;

-- Identity defaults assign IDs without a direct sequence grant.

-- +goose Down
REVOKE SELECT, INSERT, DELETE ON users, sessions, posts, comments, subscriptions,
    post_votes, comment_votes FROM greddit_app;
REVOKE SELECT, INSERT ON communities, retired_usernames FROM greddit_app;
REVOKE UPDATE (username, password_hash, recovery_hash) ON users FROM greddit_app;
REVOKE UPDATE (last_active_at) ON sessions FROM greddit_app;
REVOKE UPDATE (title, body, updated_at) ON posts FROM greddit_app;
REVOKE UPDATE (body, updated_at) ON comments FROM greddit_app;
REVOKE UPDATE (value) ON post_votes, comment_votes FROM greddit_app;
REVOKE SELECT (id, username) ON users FROM greddit_seed;
REVOKE SELECT (id, slug) ON communities FROM greddit_seed;
REVOKE SELECT (id) ON posts, comments FROM greddit_seed;
REVOKE INSERT ON users, communities, posts, comments, subscriptions,
    post_votes, comment_votes FROM greddit_seed;

DROP VIEW demo_seed_population;
DROP TABLE demo_seed_completion;
