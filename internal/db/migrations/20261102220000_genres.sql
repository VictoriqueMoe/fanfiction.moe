-- +goose Up
CREATE TABLE genres (
    name TEXT PRIMARY KEY CHECK (name = btrim(name) AND name <> '')
);

CREATE UNIQUE INDEX idx_genres_name_lower ON genres (lower(name));

INSERT INTO genres (name) VALUES
    ('Adventure'), ('Angst'), ('Crime'), ('Drama'), ('Family'), ('Fantasy'), ('Friendship'), ('General'),
    ('Horror'), ('Humour'), ('Hurt/Comfort'), ('Mystery'), ('Parody'), ('Poetry'), ('Romance'), ('Sci-Fi'),
    ('Spiritual'), ('Supernatural'), ('Suspense'), ('Tragedy'), ('Western');

INSERT INTO genres (name)
SELECT DISTINCT genre FROM fanfic_genres
ON CONFLICT DO NOTHING;

ALTER TABLE fanfic_genres DROP CONSTRAINT fanfic_genres_sort_order_check;
ALTER TABLE fanfic_genres ADD CONSTRAINT fanfic_genres_sort_order_check CHECK (sort_order >= 0);
ALTER TABLE fanfic_genres ADD CONSTRAINT fanfic_genres_genre_fkey FOREIGN KEY (genre) REFERENCES genres (name) ON UPDATE CASCADE;

-- +goose Down
ALTER TABLE fanfic_genres DROP CONSTRAINT fanfic_genres_genre_fkey;
DELETE FROM fanfic_genres WHERE sort_order > 1;
ALTER TABLE fanfic_genres DROP CONSTRAINT fanfic_genres_sort_order_check;
ALTER TABLE fanfic_genres ADD CONSTRAINT fanfic_genres_sort_order_check CHECK (sort_order IN (0, 1));

DROP TABLE genres;
