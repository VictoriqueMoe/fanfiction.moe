-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION names_vector(names TEXT[]) RETURNS tsvector AS $$
    SELECT to_tsvector('public.simple_unaccent', array_to_string(names, ' '))
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

ALTER TABLE external_titles DROP COLUMN search_vector, DROP COLUMN unspaced_vector;

ALTER TABLE external_titles
    ADD COLUMN search_vector tsvector GENERATED ALWAYS AS (
        to_tsvector('simple_unaccent', title) ||
        to_tsvector('simple_unaccent', title_en) ||
        to_tsvector('simple_unaccent', title_ja) ||
        names_vector(synonyms)
    ) STORED,
    ADD COLUMN unspaced_vector tsvector GENERATED ALWAYS AS (unspaced_vector(VARIADIC ARRAY[title, title_en, title_ja] || synonyms)) STORED;

CREATE INDEX idx_external_titles_search_vector ON external_titles USING GIN (search_vector) WITH (fastupdate = off);
CREATE INDEX idx_external_titles_unspaced_vector ON external_titles USING GIN (unspaced_vector) WITH (fastupdate = off);

-- +goose Down
ALTER TABLE external_titles DROP COLUMN search_vector, DROP COLUMN unspaced_vector;

ALTER TABLE external_titles
    ADD COLUMN search_vector tsvector GENERATED ALWAYS AS (
        to_tsvector('simple_unaccent', title) ||
        to_tsvector('simple_unaccent', title_en) ||
        to_tsvector('simple_unaccent', title_ja)
    ) STORED,
    ADD COLUMN unspaced_vector tsvector GENERATED ALWAYS AS (unspaced_vector(title, title_en, title_ja)) STORED;

CREATE INDEX idx_external_titles_search_vector ON external_titles USING GIN (search_vector) WITH (fastupdate = off);
CREATE INDEX idx_external_titles_unspaced_vector ON external_titles USING GIN (unspaced_vector) WITH (fastupdate = off);

DROP FUNCTION names_vector(TEXT[]);
