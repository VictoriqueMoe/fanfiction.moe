-- +goose Up
ALTER TABLE series ADD COLUMN cover_image_url TEXT NOT NULL DEFAULT '';

ALTER TABLE universes ADD COLUMN cover_image_url TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE universes DROP COLUMN cover_image_url;

ALTER TABLE series DROP COLUMN cover_image_url;
