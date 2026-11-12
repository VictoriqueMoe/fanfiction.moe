-- +goose Up
ALTER TABLE universes ADD COLUMN deleted_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE universes DROP COLUMN deleted_at;
