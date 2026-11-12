-- +goose Up
ALTER TABLE fanfic_reading_progress ADD COLUMN read_through INTEGER NOT NULL DEFAULT 0 CHECK (read_through >= 0);

UPDATE fanfic_reading_progress SET read_through = chapter_number - 1;

-- +goose Down
ALTER TABLE fanfic_reading_progress DROP COLUMN read_through;
