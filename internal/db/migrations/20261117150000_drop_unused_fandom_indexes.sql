-- +goose Up
DROP INDEX idx_categories_media_popular;
DROP INDEX idx_categories_media_letter_popular;

-- +goose Down
CREATE INDEX idx_categories_media_popular ON categories (media_type, story_count DESC, name)
    WHERE kind = 'media' AND merged_into IS NULL;
CREATE INDEX idx_categories_media_letter_popular ON categories (media_type, first_letter, story_count DESC, name)
    WHERE kind = 'media' AND merged_into IS NULL;
