-- +goose Up
INSERT INTO permissions (name, label, restricted, position) VALUES
    ('edit_any_character', 'Edit any original character', FALSE, 18),
    ('delete_any_character', 'Delete any original character', FALSE, 19);

-- +goose Down
DELETE FROM permissions WHERE name IN ('edit_any_character', 'delete_any_character');
