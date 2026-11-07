-- +goose Up
ALTER TABLE import_held_characters RENAME TO pending_characters;
ALTER INDEX idx_import_held_characters_category_id RENAME TO idx_pending_characters_category_id;

DROP TABLE external_sync;
DROP INDEX idx_external_titles_unfetched;
DROP INDEX idx_external_titles_airing;

-- +goose Down
CREATE INDEX idx_external_titles_airing ON external_titles (media_type, fetched_at) WHERE airing;
CREATE INDEX idx_external_titles_unfetched ON external_titles (media_type, popularity DESC) WHERE fetched_at IS NULL;

CREATE TABLE external_sync (
    media_type TEXT PRIMARY KEY REFERENCES media_types(slug),
    next_page INTEGER NOT NULL DEFAULT 1 CHECK (next_page > 0),
    pages_done BOOLEAN NOT NULL DEFAULT FALSE,
    paused_until TIMESTAMPTZ,
    filled_at TIMESTAMPTZ
);

ALTER INDEX idx_pending_characters_category_id RENAME TO idx_import_held_characters_category_id;
ALTER TABLE pending_characters RENAME TO import_held_characters;
