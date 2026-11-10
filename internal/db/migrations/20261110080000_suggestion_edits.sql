-- +goose Up
ALTER TABLE suggestions ADD COLUMN edited_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE suggestions DROP COLUMN edited_at;
