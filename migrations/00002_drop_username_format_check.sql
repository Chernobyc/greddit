-- +goose Up
ALTER TABLE users DROP CONSTRAINT users_username_format;

-- +goose Down
ALTER TABLE users
    ADD CONSTRAINT users_username_format CHECK (username ~ '^[a-z0-9_]{3,32}$');
