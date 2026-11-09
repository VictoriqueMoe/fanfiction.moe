-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION unspaced_vector(VARIADIC value TEXT[]) RETURNS tsvector AS $$
    SELECT array_to_tsvector(ARRAY(
        SELECT DISTINCT gram
        FROM unnest(value) AS part, unnest(public.unspaced_grams(part, 1) || public.unspaced_grams(part, 2)) AS gram
    ))
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION unspaced_query(value TEXT) RETURNS tsquery AS $$
    SELECT CASE WHEN cardinality(grams) = 0 THEN NULL
                ELSE array_to_string(ARRAY(SELECT quote_literal(gram) FROM unnest(grams) AS gram), ' & ')::tsquery
           END
    FROM (SELECT public.unspaced_grams(value, 2) AS grams) AS query
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION list_search_query(query TEXT, prefix TEXT) RETURNS tsquery AS $$
    SELECT websearch_to_tsquery('public.simple_unaccent', query) || to_tsquery('public.simple_unaccent', prefix)
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION list_search_query(query TEXT, prefix TEXT) RETURNS tsquery AS $$
    SELECT websearch_to_tsquery('simple_unaccent', query) || to_tsquery('simple_unaccent', prefix)
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION unspaced_query(value TEXT) RETURNS tsquery AS $$
    SELECT CASE WHEN cardinality(grams) = 0 THEN NULL
                ELSE array_to_string(ARRAY(SELECT quote_literal(gram) FROM unnest(grams) AS gram), ' & ')::tsquery
           END
    FROM (SELECT unspaced_grams(value, 2) AS grams) AS query
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION unspaced_vector(VARIADIC value TEXT[]) RETURNS tsvector AS $$
    SELECT array_to_tsvector(ARRAY(
        SELECT DISTINCT gram
        FROM unnest(value) AS part, unnest(unspaced_grams(part, 1) || unspaced_grams(part, 2)) AS gram
    ))
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd
