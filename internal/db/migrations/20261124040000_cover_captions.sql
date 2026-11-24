-- +goose Up
ALTER TABLE fanfics ADD COLUMN cover_caption TEXT NOT NULL DEFAULT '';
ALTER TABLE series ADD COLUMN cover_caption TEXT NOT NULL DEFAULT '';
ALTER TABLE universes ADD COLUMN cover_caption TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE universes DROP COLUMN cover_caption;
ALTER TABLE series DROP COLUMN cover_caption;
ALTER TABLE fanfics DROP COLUMN cover_caption;
