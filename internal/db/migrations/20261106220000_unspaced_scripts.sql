-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION unspaced_grams(value TEXT, size INT) RETURNS TEXT[] AS $$
    SELECT coalesce(array_agg(DISTINCT substr(run[1], i, size)), '{}')
    FROM regexp_matches(coalesce(value, ''), '[฀-໿က-႟ក-៿぀-ヿ㐀-䶿一-鿿가-힯豈-﫿ｦ-ﾟ]+', 'g') AS run,
         generate_series(1, greatest(char_length(run[1]) - size + 1, 1)) AS i
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION unspaced_vector(VARIADIC value TEXT[]) RETURNS tsvector AS $$
    SELECT array_to_tsvector(ARRAY(
        SELECT DISTINCT gram
        FROM unnest(value) AS part, unnest(unspaced_grams(part, 1) || unspaced_grams(part, 2)) AS gram
    ))
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION unspaced_query(value TEXT) RETURNS tsquery AS $$
    SELECT CASE WHEN cardinality(grams) = 0 THEN NULL
                ELSE array_to_string(ARRAY(SELECT quote_literal(gram) FROM unnest(grams) AS gram), ' & ')::tsquery
           END
    FROM (SELECT unspaced_grams(value, 2) AS grams) AS query
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

ALTER TABLE fanfics ADD COLUMN unspaced_vector tsvector GENERATED ALWAYS AS (unspaced_vector(title, summary)) STORED;
CREATE INDEX idx_fanfics_unspaced_vector ON fanfics USING GIN (unspaced_vector) WITH (fastupdate = off);

ALTER TABLE fanfic_tags ADD COLUMN unspaced_vector tsvector GENERATED ALWAYS AS (unspaced_vector(tag::text)) STORED;
CREATE INDEX idx_fanfic_tags_unspaced_vector ON fanfic_tags USING GIN (unspaced_vector) WITH (fastupdate = off);

ALTER TABLE categories ADD COLUMN unspaced_vector tsvector GENERATED ALWAYS AS (unspaced_vector(name::text)) STORED;
CREATE INDEX idx_categories_unspaced_vector ON categories USING GIN (unspaced_vector) WITH (fastupdate = off);

ALTER TABLE category_aliases ADD COLUMN unspaced_vector tsvector GENERATED ALWAYS AS (unspaced_vector(alias::text)) STORED;
CREATE INDEX idx_category_aliases_unspaced_vector ON category_aliases USING GIN (unspaced_vector) WITH (fastupdate = off);

ALTER TABLE characters ADD COLUMN unspaced_vector tsvector GENERATED ALWAYS AS (unspaced_vector(name::text)) STORED;
CREATE INDEX idx_characters_unspaced_vector ON characters USING GIN (unspaced_vector) WITH (fastupdate = off);

ALTER TABLE character_aliases ADD COLUMN unspaced_vector tsvector GENERATED ALWAYS AS (unspaced_vector(alias::text)) STORED;
CREATE INDEX idx_character_aliases_unspaced_vector ON character_aliases USING GIN (unspaced_vector) WITH (fastupdate = off);

ALTER TABLE users ADD COLUMN unspaced_vector tsvector GENERATED ALWAYS AS (unspaced_vector(display_name, username, bio)) STORED;
CREATE INDEX idx_users_unspaced_vector ON users USING GIN (unspaced_vector) WITH (fastupdate = off);

-- +goose Down
ALTER TABLE users DROP COLUMN unspaced_vector;
ALTER TABLE character_aliases DROP COLUMN unspaced_vector;
ALTER TABLE characters DROP COLUMN unspaced_vector;
ALTER TABLE category_aliases DROP COLUMN unspaced_vector;
ALTER TABLE categories DROP COLUMN unspaced_vector;
ALTER TABLE fanfic_tags DROP COLUMN unspaced_vector;
ALTER TABLE fanfics DROP COLUMN unspaced_vector;

DROP FUNCTION unspaced_query(TEXT);
DROP FUNCTION unspaced_vector(TEXT[]);
DROP FUNCTION unspaced_grams(TEXT, INT);
