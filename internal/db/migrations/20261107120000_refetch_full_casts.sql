-- +goose Up
UPDATE external_titles
SET queued_at = NOW(), linked = FALSE
WHERE fetched_at IS NOT NULL AND category_id IS NOT NULL;

-- +goose Down
