-- +goose Up
ALTER TABLE users
    ADD COLUMN dob TEXT NOT NULL DEFAULT '',
    ADD COLUMN dob_public BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE users
    DROP COLUMN dob_public,
    DROP COLUMN dob;
