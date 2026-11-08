-- +goose Up
ALTER TABLE external_characters ADD COLUMN details_fetched_at TIMESTAMPTZ;

-- +goose Down
ALTER TABLE external_characters DROP COLUMN details_fetched_at;
