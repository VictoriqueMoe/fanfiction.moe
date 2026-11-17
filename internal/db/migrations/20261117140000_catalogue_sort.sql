-- +goose Up
CREATE INDEX idx_categories_media_popular_all ON categories
    (media_type, (story_count + mature_story_count + not_rated_story_count) DESC, name)
    WHERE kind = 'media' AND merged_into IS NULL;
CREATE INDEX idx_categories_media_letter_popular_all ON categories
    (media_type, first_letter, (story_count + mature_story_count + not_rated_story_count) DESC, name)
    WHERE kind = 'media' AND merged_into IS NULL;
CREATE INDEX idx_categories_media_popular_unhidden ON categories
    (media_type, (story_count + not_rated_story_count) DESC, name)
    WHERE kind = 'media' AND merged_into IS NULL;
CREATE INDEX idx_categories_media_letter_popular_unhidden ON categories
    (media_type, first_letter, (story_count + not_rated_story_count) DESC, name)
    WHERE kind = 'media' AND merged_into IS NULL;

-- +goose Down
DROP INDEX idx_categories_media_letter_popular_unhidden;
DROP INDEX idx_categories_media_popular_unhidden;
DROP INDEX idx_categories_media_letter_popular_all;
DROP INDEX idx_categories_media_popular_all;
