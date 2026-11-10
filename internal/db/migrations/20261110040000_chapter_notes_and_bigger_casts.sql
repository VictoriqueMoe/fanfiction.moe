-- +goose Up
ALTER TABLE fanfic_characters DROP CONSTRAINT fanfic_characters_position_check;
ALTER TABLE fanfic_characters ADD CONSTRAINT fanfic_characters_position_check CHECK (position BETWEEN 0 AND 19);

ALTER TABLE fanfic_chapters ADD COLUMN notes_before TEXT NOT NULL DEFAULT '';
ALTER TABLE fanfic_chapters ADD COLUMN notes_after TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE fanfic_chapters DROP COLUMN notes_after;
ALTER TABLE fanfic_chapters DROP COLUMN notes_before;

DELETE FROM fanfic_characters WHERE position > 3;
ALTER TABLE fanfic_characters DROP CONSTRAINT fanfic_characters_position_check;
ALTER TABLE fanfic_characters ADD CONSTRAINT fanfic_characters_position_check CHECK (position BETWEEN 0 AND 3);
