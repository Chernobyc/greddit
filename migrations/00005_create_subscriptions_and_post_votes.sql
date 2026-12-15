-- +goose Up
CREATE TABLE subscriptions (
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    community_id bigint NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, community_id)
);

CREATE TABLE post_votes (
    post_id bigint NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    value smallint NOT NULL CHECK (value IN (-1, 1)),
    PRIMARY KEY (post_id, user_id)
);

-- +goose Down
DROP TABLE post_votes;
DROP TABLE subscriptions;
