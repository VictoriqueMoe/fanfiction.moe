-- +goose Up
ALTER TABLE users ADD COLUMN allow_kudos BOOLEAN NOT NULL DEFAULT TRUE;

-- +goose Down
ALTER TABLE users DROP COLUMN allow_kudos;
