-- +goose Up
ALTER TABLE users ADD COLUMN notification_popups BOOLEAN NOT NULL DEFAULT TRUE;

-- +goose Down
ALTER TABLE users DROP COLUMN notification_popups;
