-- +goose Up
ALTER TABLE categories ADD COLUMN different_work BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE categories DROP COLUMN different_work;
