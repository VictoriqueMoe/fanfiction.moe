-- +goose Up
ALTER TABLE users ALTER COLUMN search_vector SET EXPRESSION AS (
    setweight(to_tsvector('simple_unaccent', coalesce(display_name, '')), 'A') ||
    setweight(to_tsvector('simple_unaccent', coalesce(username, '')), 'A')
);
ALTER TABLE users ALTER COLUMN unspaced_vector SET EXPRESSION AS (unspaced_vector(display_name, username));

-- +goose Down
ALTER TABLE users ALTER COLUMN unspaced_vector SET EXPRESSION AS (unspaced_vector(display_name, username, bio));
ALTER TABLE users ALTER COLUMN search_vector SET EXPRESSION AS (
    setweight(to_tsvector('simple_unaccent', coalesce(display_name, '')), 'A') ||
    setweight(to_tsvector('simple_unaccent', coalesce(username, '')), 'A') ||
    setweight(to_tsvector('simple_unaccent', coalesce(bio, '')), 'B')
);
