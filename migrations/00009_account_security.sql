-- +goose Up
ALTER TABLE users ADD COLUMN recovery_hash bytea;
ALTER TABLE sessions ADD COLUMN last_active_at timestamptz NOT NULL DEFAULT now();
CREATE INDEX sessions_user_idx ON sessions (user_id);

CREATE TABLE retired_usernames (
    username text PRIMARY KEY,
    account_deleted boolean NOT NULL
);

ALTER TABLE posts DROP CONSTRAINT posts_author_id_fkey, ALTER COLUMN author_id DROP NOT NULL,
    ADD FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE comments DROP CONSTRAINT comments_author_id_fkey, ALTER COLUMN author_id DROP NOT NULL,
    ADD FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE SET NULL;
ALTER TABLE communities DROP CONSTRAINT communities_creator_id_fkey, ALTER COLUMN creator_id DROP NOT NULL,
    ADD FOREIGN KEY (creator_id) REFERENCES users(id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE posts DROP CONSTRAINT posts_author_id_fkey, ALTER COLUMN author_id SET NOT NULL,
    ADD FOREIGN KEY (author_id) REFERENCES users(id);
ALTER TABLE comments DROP CONSTRAINT comments_author_id_fkey, ALTER COLUMN author_id SET NOT NULL,
    ADD FOREIGN KEY (author_id) REFERENCES users(id);
ALTER TABLE communities DROP CONSTRAINT communities_creator_id_fkey, ALTER COLUMN creator_id SET NOT NULL,
    ADD FOREIGN KEY (creator_id) REFERENCES users(id);
DROP TABLE retired_usernames;
DROP INDEX sessions_user_idx;
ALTER TABLE sessions DROP COLUMN last_active_at;
ALTER TABLE users DROP COLUMN recovery_hash;
