-- +goose Up
ALTER TABLE users ADD COLUMN hide_mature BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE users DROP COLUMN hide_mature;
