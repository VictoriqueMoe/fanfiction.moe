-- +goose Up
CREATE TABLE catalogue_seeds (
    media_type TEXT PRIMARY KEY REFERENCES media_types(slug),
    version INTEGER NOT NULL CHECK (version > 0),
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE catalogue_seeds;
