-- +goose Up
ALTER TABLE external_titles ADD COLUMN from_list BOOLEAN NOT NULL DEFAULT FALSE;

CREATE INDEX idx_external_titles_pickable ON external_titles (media_type) WHERE from_list AND category_id IS NULL;

-- +goose Down
DROP INDEX idx_external_titles_pickable;
ALTER TABLE external_titles DROP COLUMN from_list;
