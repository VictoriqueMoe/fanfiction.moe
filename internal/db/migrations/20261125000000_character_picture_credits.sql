-- +goose Up
ALTER TABLE characters
    ADD COLUMN image_credit TEXT NOT NULL DEFAULT '',
    ADD COLUMN image_source_url TEXT NOT NULL DEFAULT '';

UPDATE external_characters ec
SET details_fetched_at = NULL
FROM characters ch
WHERE ch.id = ec.character_id AND ec.source = 'wikidata' AND ec.details_fetched_at IS NOT NULL AND ch.image_url = '';

-- +goose Down
ALTER TABLE characters
    DROP COLUMN image_source_url,
    DROP COLUMN image_credit;
