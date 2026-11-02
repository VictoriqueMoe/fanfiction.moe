-- +goose Up
DROP INDEX idx_categories_name_trgm;
DROP INDEX idx_category_aliases_alias_trgm;
DROP INDEX idx_characters_name_trgm;
DROP INDEX idx_character_aliases_alias_trgm;
DROP INDEX idx_fanfics_summary_trgm;
DROP FUNCTION name_words(TEXT);
DROP FUNCTION fold_name(TEXT);

DROP TRIGGER fanfics_search_vector_update ON fanfics;
DROP FUNCTION fanfics_search_vector();
DROP INDEX idx_fanfics_search_vector;
ALTER TABLE fanfics DROP COLUMN search_vector;

ALTER TABLE fanfics
    ADD COLUMN search_vector tsvector
        GENERATED ALWAYS AS (
            setweight(to_tsvector(CASE language
                WHEN 'ar' THEN 'arabic'::regconfig
                WHEN 'ca' THEN 'catalan'::regconfig
                WHEN 'da' THEN 'danish'::regconfig
                WHEN 'nl' THEN 'dutch'::regconfig
                WHEN 'en' THEN 'english'::regconfig
                WHEN 'fi' THEN 'finnish'::regconfig
                WHEN 'fr' THEN 'french'::regconfig
                WHEN 'de' THEN 'german'::regconfig
                WHEN 'el' THEN 'greek'::regconfig
                WHEN 'hi' THEN 'hindi'::regconfig
                WHEN 'hu' THEN 'hungarian'::regconfig
                WHEN 'id' THEN 'indonesian'::regconfig
                WHEN 'ga' THEN 'irish'::regconfig
                WHEN 'it' THEN 'italian'::regconfig
                WHEN 'lt' THEN 'lithuanian'::regconfig
                WHEN 'no' THEN 'norwegian'::regconfig
                WHEN 'pt' THEN 'portuguese'::regconfig
                WHEN 'ro' THEN 'romanian'::regconfig
                WHEN 'ru' THEN 'russian'::regconfig
                WHEN 'sr' THEN 'serbian'::regconfig
                WHEN 'es' THEN 'spanish'::regconfig
                WHEN 'sv' THEN 'swedish'::regconfig
                WHEN 'ta' THEN 'tamil'::regconfig
                WHEN 'tr' THEN 'turkish'::regconfig
                ELSE 'simple'::regconfig
            END, coalesce(title, '')), 'A') ||
            setweight(to_tsvector(CASE language
                WHEN 'ar' THEN 'arabic'::regconfig
                WHEN 'ca' THEN 'catalan'::regconfig
                WHEN 'da' THEN 'danish'::regconfig
                WHEN 'nl' THEN 'dutch'::regconfig
                WHEN 'en' THEN 'english'::regconfig
                WHEN 'fi' THEN 'finnish'::regconfig
                WHEN 'fr' THEN 'french'::regconfig
                WHEN 'de' THEN 'german'::regconfig
                WHEN 'el' THEN 'greek'::regconfig
                WHEN 'hi' THEN 'hindi'::regconfig
                WHEN 'hu' THEN 'hungarian'::regconfig
                WHEN 'id' THEN 'indonesian'::regconfig
                WHEN 'ga' THEN 'irish'::regconfig
                WHEN 'it' THEN 'italian'::regconfig
                WHEN 'lt' THEN 'lithuanian'::regconfig
                WHEN 'no' THEN 'norwegian'::regconfig
                WHEN 'pt' THEN 'portuguese'::regconfig
                WHEN 'ro' THEN 'romanian'::regconfig
                WHEN 'ru' THEN 'russian'::regconfig
                WHEN 'sr' THEN 'serbian'::regconfig
                WHEN 'es' THEN 'spanish'::regconfig
                WHEN 'sv' THEN 'swedish'::regconfig
                WHEN 'ta' THEN 'tamil'::regconfig
                WHEN 'tr' THEN 'turkish'::regconfig
                ELSE 'simple'::regconfig
            END, coalesce(summary, '')), 'B') ||
            setweight(to_tsvector('simple', coalesce(title, '')), 'C') ||
            setweight(to_tsvector('simple', coalesce(summary, '')), 'D')
        ) STORED;
CREATE INDEX idx_fanfics_search_vector ON fanfics USING GIN (search_vector) WITH (fastupdate = off);
ALTER INDEX idx_fanfics_title_trgm SET (fastupdate = off);

ALTER TABLE fanfic_tags
    ADD COLUMN search_vector tsvector
        GENERATED ALWAYS AS (to_tsvector('simple', coalesce(tag::text, ''))) STORED;
CREATE INDEX idx_fanfic_tags_search_vector ON fanfic_tags USING GIN (search_vector) WITH (fastupdate = off);

ALTER TABLE categories
    ADD COLUMN search_vector tsvector
        GENERATED ALWAYS AS (to_tsvector('simple', coalesce(name::text, ''))) STORED;
CREATE INDEX idx_categories_search_vector ON categories USING GIN (search_vector) WITH (fastupdate = off);
CREATE INDEX idx_categories_name_trgm ON categories USING GIN ((name::text) gin_trgm_ops) WITH (fastupdate = off);

ALTER TABLE category_aliases
    ADD COLUMN search_vector tsvector
        GENERATED ALWAYS AS (to_tsvector('simple', coalesce(alias::text, ''))) STORED;
CREATE INDEX idx_category_aliases_search_vector ON category_aliases USING GIN (search_vector) WITH (fastupdate = off);
CREATE INDEX idx_category_aliases_alias_trgm ON category_aliases USING GIN ((alias::text) gin_trgm_ops) WITH (fastupdate = off);

ALTER TABLE characters
    ADD COLUMN search_vector tsvector
        GENERATED ALWAYS AS (to_tsvector('simple', coalesce(name::text, ''))) STORED;
CREATE INDEX idx_characters_search_vector ON characters USING GIN (search_vector) WITH (fastupdate = off);
CREATE INDEX idx_characters_name_trgm ON characters USING GIN ((name::text) gin_trgm_ops) WITH (fastupdate = off);

ALTER TABLE character_aliases
    ADD COLUMN search_vector tsvector
        GENERATED ALWAYS AS (to_tsvector('simple', coalesce(alias::text, ''))) STORED;
CREATE INDEX idx_character_aliases_search_vector ON character_aliases USING GIN (search_vector) WITH (fastupdate = off);
CREATE INDEX idx_character_aliases_alias_trgm ON character_aliases USING GIN ((alias::text) gin_trgm_ops) WITH (fastupdate = off);

ALTER INDEX idx_users_search_vector SET (fastupdate = off);
ALTER INDEX idx_users_display_name_trgm SET (fastupdate = off);
ALTER INDEX idx_users_username_trgm SET (fastupdate = off);

-- +goose Down
ALTER INDEX idx_users_search_vector RESET (fastupdate);
ALTER INDEX idx_users_display_name_trgm RESET (fastupdate);
ALTER INDEX idx_users_username_trgm RESET (fastupdate);

DROP INDEX idx_character_aliases_alias_trgm;
DROP INDEX idx_character_aliases_search_vector;
ALTER TABLE character_aliases DROP COLUMN search_vector;

DROP INDEX idx_characters_name_trgm;
DROP INDEX idx_characters_search_vector;
ALTER TABLE characters DROP COLUMN search_vector;

DROP INDEX idx_category_aliases_alias_trgm;
DROP INDEX idx_category_aliases_search_vector;
ALTER TABLE category_aliases DROP COLUMN search_vector;

DROP INDEX idx_categories_name_trgm;
DROP INDEX idx_categories_search_vector;
ALTER TABLE categories DROP COLUMN search_vector;

DROP INDEX idx_fanfic_tags_search_vector;
ALTER TABLE fanfic_tags DROP COLUMN search_vector;

ALTER INDEX idx_fanfics_title_trgm RESET (fastupdate);
DROP INDEX idx_fanfics_search_vector;
ALTER TABLE fanfics DROP COLUMN search_vector;
ALTER TABLE fanfics ADD COLUMN search_vector TSVECTOR NOT NULL DEFAULT ''::tsvector;

-- +goose StatementBegin
CREATE FUNCTION fanfics_search_vector() RETURNS trigger AS $$
DECLARE
    config REGCONFIG;
BEGIN
    SELECT search_config INTO config FROM languages WHERE code = NEW.language;
    NEW.search_vector :=
        setweight(to_tsvector(COALESCE(config, 'simple'::regconfig), NEW.title), 'A') ||
        setweight(to_tsvector(COALESCE(config, 'simple'::regconfig), NEW.summary), 'B') ||
        setweight(to_tsvector('simple'::regconfig, NEW.title), 'C') ||
        setweight(to_tsvector('simple'::regconfig, NEW.summary), 'D');
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER fanfics_search_vector_update
    BEFORE INSERT OR UPDATE OF title, summary, language ON fanfics
    FOR EACH ROW EXECUTE FUNCTION fanfics_search_vector();
UPDATE fanfics SET title = title;
CREATE INDEX idx_fanfics_search_vector ON fanfics USING GIN (search_vector) WITH (fastupdate = off);

-- +goose StatementBegin
CREATE FUNCTION fold_name(value TEXT) RETURNS TEXT AS $$
    SELECT lower(regexp_replace(normalize(value, NFKC), '[^[:alnum:]]+', '', 'g'));
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION name_words(value TEXT) RETURNS TEXT[] AS $$
    SELECT array_remove(regexp_split_to_array(lower(normalize(value, NFKC)), '[^[:alnum:]]+'), '');
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

CREATE INDEX idx_fanfics_summary_trgm ON fanfics USING GIN (summary gin_trgm_ops);
CREATE INDEX idx_categories_name_trgm ON categories USING GIN (fold_name(name::text) gin_trgm_ops);
CREATE INDEX idx_category_aliases_alias_trgm ON category_aliases USING GIN (fold_name(alias::text) gin_trgm_ops);
CREATE INDEX idx_characters_name_trgm ON characters USING GIN (fold_name(name::text) gin_trgm_ops);
CREATE INDEX idx_character_aliases_alias_trgm ON character_aliases USING GIN (fold_name(alias::text) gin_trgm_ops);
