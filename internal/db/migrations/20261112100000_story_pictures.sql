-- +goose Up
CREATE TABLE fanfic_unused_images (
    url TEXT PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_fanfic_unused_images_user ON fanfic_unused_images (user_id);

CREATE TABLE fanfic_chapter_images (
    chapter_id UUID NOT NULL REFERENCES fanfic_chapters(id) ON DELETE CASCADE,
    url TEXT NOT NULL,
    PRIMARY KEY (chapter_id, url)
);

CREATE INDEX idx_fanfic_chapter_images_url ON fanfic_chapter_images (url);

ALTER TABLE fanfic_chapters ADD COLUMN waiting_pictures INTEGER NOT NULL DEFAULT 0 CHECK (waiting_pictures >= 0);

-- +goose Down
ALTER TABLE fanfic_chapters DROP COLUMN waiting_pictures;
DROP TABLE fanfic_chapter_images;
DROP TABLE fanfic_unused_images;
