-- +goose Up
CREATE TABLE comment_votes (
    comment_id bigint NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    value smallint NOT NULL CHECK (value IN (-1, 1)),
    PRIMARY KEY (comment_id, user_id)
);

-- +goose Down
DROP TABLE comment_votes;
