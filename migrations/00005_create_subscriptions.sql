-- +goose Up
CREATE TABLE subscriptions (
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    community_id bigint NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, community_id)
);

-- +goose Down
DROP TABLE subscriptions;
