-- +goose Up
CREATE INDEX idx_external_titles_unfetched ON external_titles (kind, from_list DESC, popularity DESC) WHERE fetched_at IS NULL AND queued_at IS NULL;

-- +goose Down
DROP INDEX idx_external_titles_unfetched;
