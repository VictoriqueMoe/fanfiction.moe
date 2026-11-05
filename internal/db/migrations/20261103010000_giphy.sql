-- +goose Up
CREATE TABLE giphy_favourites (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    giphy_id TEXT NOT NULL,
    url TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    preview_url TEXT NOT NULL DEFAULT '',
    width INTEGER NOT NULL DEFAULT 0,
    height INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, giphy_id)
);

CREATE TABLE banned_giphy (
    kind TEXT NOT NULL,
    value TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by TEXT,
    reason TEXT,
    PRIMARY KEY (kind, value)
);

-- +goose Down
DROP TABLE banned_giphy;
DROP TABLE giphy_favourites;
