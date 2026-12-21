-- +goose Up
CREATE TABLE push_installations (
    installation_id TEXT PRIMARY KEY,
    session_token TEXT NOT NULL UNIQUE REFERENCES sessions(token) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE push_installations;
