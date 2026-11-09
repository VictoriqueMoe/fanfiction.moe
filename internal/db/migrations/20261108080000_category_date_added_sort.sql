-- +goose Up
CREATE INDEX idx_categories_media_created ON categories (media_type, created_at, id)
    WHERE kind = 'media' AND merged_into IS NULL;
CREATE INDEX idx_categories_media_letter_created ON categories (media_type, first_letter, created_at, id)
    WHERE kind = 'media' AND merged_into IS NULL;

-- +goose Down
DROP INDEX idx_categories_media_letter_created;
DROP INDEX idx_categories_media_created;
