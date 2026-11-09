-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION list_search_query(query TEXT, prefix TEXT) RETURNS tsquery AS $$
    SELECT websearch_to_tsquery('simple_unaccent', query) || to_tsquery('simple_unaccent', prefix)
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

ALTER TABLE series ADD COLUMN search_vector tsvector GENERATED ALWAYS AS (
    to_tsvector('simple_unaccent', coalesce(title, '') || ' ' || coalesce(summary, ''))
) STORED;
CREATE INDEX idx_series_search_vector ON series USING GIN (search_vector) WITH (fastupdate = off);

ALTER TABLE series ADD COLUMN unspaced_vector tsvector GENERATED ALWAYS AS (unspaced_vector(title, summary)) STORED;
CREATE INDEX idx_series_unspaced_vector ON series USING GIN (unspaced_vector) WITH (fastupdate = off);

-- +goose Down
DROP INDEX idx_series_unspaced_vector;
ALTER TABLE series DROP COLUMN unspaced_vector;

DROP INDEX idx_series_search_vector;
ALTER TABLE series DROP COLUMN search_vector;

DROP FUNCTION list_search_query(TEXT, TEXT);
