-- +goose Up
ALTER TABLE characters ADD COLUMN fan_made BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE characters ADD CONSTRAINT characters_fan_made_check CHECK (NOT (fan_made AND is_original));

-- +goose Down
ALTER TABLE characters DROP CONSTRAINT characters_fan_made_check;
ALTER TABLE characters DROP COLUMN fan_made;
