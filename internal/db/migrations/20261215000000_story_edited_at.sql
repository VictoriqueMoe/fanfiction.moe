-- +goose Up
ALTER TABLE fanfics
    ADD COLUMN edited_at TIMESTAMPTZ NOT NULL DEFAULT NOW();

UPDATE fanfics SET edited_at = updated_at;

-- +goose Down
ALTER TABLE fanfics
    DROP COLUMN edited_at;
