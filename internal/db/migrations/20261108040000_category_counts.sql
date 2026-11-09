-- +goose Up
ALTER TABLE categories
    ADD COLUMN story_count INTEGER NOT NULL DEFAULT 0 CHECK (story_count >= 0),
    ADD COLUMN public_story_count INTEGER NOT NULL DEFAULT 0 CHECK (public_story_count >= 0),
    ADD COLUMN first_letter TEXT GENERATED ALWAYS AS (
        CASE
            WHEN upper(left(normalize(name::text, NFKD), 1) COLLATE "C") ~ '^[A-Z]$'
                THEN upper(left(normalize(name::text, NFKD), 1) COLLATE "C")
            ELSE '#'
        END
    ) STORED;

CREATE TABLE category_totals (
    scope TEXT PRIMARY KEY,
    category_count INTEGER NOT NULL DEFAULT 0 CHECK (category_count >= 0),
    story_count BIGINT NOT NULL DEFAULT 0 CHECK (story_count >= 0),
    public_story_count BIGINT NOT NULL DEFAULT 0 CHECK (public_story_count >= 0)
);

UPDATE categories c
SET story_count = counted.stories, public_story_count = counted.public_stories
FROM (
    SELECT fc.category_id,
           COUNT(*) FILTER (WHERE f.status <> 'draft') AS stories,
           COUNT(*) FILTER (WHERE f.status <> 'draft' AND f.visibility = 'public') AS public_stories
    FROM fanfic_categories fc
    JOIN fanfics f ON f.id = fc.fanfic_id
    GROUP BY fc.category_id
) counted
WHERE c.id = counted.category_id;

ALTER TABLE fanfic_categories
    ADD COLUMN updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ADD COLUMN published_at TIMESTAMPTZ,
    ADD COLUMN view_count INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN word_count INTEGER NOT NULL DEFAULT 0;

UPDATE fanfic_categories fc
SET updated_at = f.updated_at, published_at = f.published_at, view_count = f.view_count, word_count = f.word_count
FROM fanfics f
WHERE f.id = fc.fanfic_id;

-- +goose StatementBegin
CREATE FUNCTION fanfic_categories_copy_sort_keys() RETURNS TRIGGER AS $$
BEGIN
    SELECT f.updated_at, f.published_at, f.view_count, f.word_count
    INTO NEW.updated_at, NEW.published_at, NEW.view_count, NEW.word_count
    FROM fanfics f
    WHERE f.id = NEW.fanfic_id;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER fanfic_categories_copy_sort_keys
    BEFORE INSERT ON fanfic_categories
    FOR EACH ROW EXECUTE FUNCTION fanfic_categories_copy_sort_keys();

-- +goose StatementBegin
CREATE FUNCTION fanfics_keep_sort_keys() RETURNS TRIGGER AS $$
BEGIN
    UPDATE fanfic_categories
    SET updated_at = NEW.updated_at, published_at = NEW.published_at, view_count = NEW.view_count, word_count = NEW.word_count
    WHERE fanfic_id = NEW.id;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER fanfics_keep_sort_keys
    AFTER UPDATE OF updated_at, published_at, view_count, word_count ON fanfics
    FOR EACH ROW
    WHEN (OLD.updated_at IS DISTINCT FROM NEW.updated_at
          OR OLD.published_at IS DISTINCT FROM NEW.published_at
          OR OLD.view_count IS DISTINCT FROM NEW.view_count
          OR OLD.word_count IS DISTINCT FROM NEW.word_count)
    EXECUTE FUNCTION fanfics_keep_sort_keys();

-- +goose StatementBegin
CREATE FUNCTION fanfic_categories_count() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    UPDATE categories c
    SET story_count = c.story_count + direction * counted.stories,
        public_story_count = c.public_story_count + direction * counted.public_stories
    FROM (
        SELECT x.category_id,
               COUNT(*)::int AS stories,
               COUNT(*) FILTER (WHERE f.visibility = 'public')::int AS public_stories
        FROM changed x
        JOIN fanfics f ON f.id = x.fanfic_id
        WHERE f.status <> 'draft'
        GROUP BY x.category_id
    ) counted
    WHERE c.id = counted.category_id;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER fanfic_categories_added
    AFTER INSERT ON fanfic_categories
    REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION fanfic_categories_count('1');

CREATE TRIGGER fanfic_categories_removed
    AFTER DELETE ON fanfic_categories
    REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION fanfic_categories_count('-1');

-- +goose StatementBegin
CREATE FUNCTION fanfic_categories_recount() RETURNS TRIGGER AS $$
BEGIN
    UPDATE categories c
    SET story_count = c.story_count + counted.stories,
        public_story_count = c.public_story_count + counted.public_stories
    FROM (
        SELECT moved.category_id,
               SUM(moved.direction)::int AS stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.visibility = 'public'), 0)::int AS public_stories
        FROM (
            SELECT category_id, fanfic_id, 1 AS direction FROM after_rows
            UNION ALL
            SELECT category_id, fanfic_id, -1 FROM before_rows
        ) moved
        JOIN fanfics f ON f.id = moved.fanfic_id
        WHERE f.status <> 'draft'
        GROUP BY moved.category_id
        HAVING SUM(moved.direction) <> 0
    ) counted
    WHERE c.id = counted.category_id;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER fanfic_categories_moved
    AFTER UPDATE ON fanfic_categories
    REFERENCING OLD TABLE AS before_rows NEW TABLE AS after_rows
    FOR EACH STATEMENT EXECUTE FUNCTION fanfic_categories_recount();

-- +goose StatementBegin
CREATE FUNCTION fanfics_recount_categories() RETURNS TRIGGER AS $$
DECLARE
    stories INTEGER;
    public_stories INTEGER;
BEGIN
    IF TG_OP = 'DELETE' THEN
        stories := -(OLD.status <> 'draft')::int;
        public_stories := -(OLD.status <> 'draft' AND OLD.visibility = 'public')::int;
    ELSE
        stories := (NEW.status <> 'draft')::int - (OLD.status <> 'draft')::int;
        public_stories := (NEW.status <> 'draft' AND NEW.visibility = 'public')::int - (OLD.status <> 'draft' AND OLD.visibility = 'public')::int;
    END IF;

    IF stories <> 0 OR public_stories <> 0 THEN
        UPDATE categories c
        SET story_count = c.story_count + stories,
            public_story_count = c.public_story_count + public_stories
        FROM fanfic_categories fc
        WHERE fc.fanfic_id = OLD.id AND c.id = fc.category_id;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER fanfics_recount_categories_update
    AFTER UPDATE OF status, visibility ON fanfics
    FOR EACH ROW EXECUTE FUNCTION fanfics_recount_categories();

CREATE TRIGGER fanfics_recount_categories_delete
    BEFORE DELETE ON fanfics
    FOR EACH ROW EXECUTE FUNCTION fanfics_recount_categories();

CREATE INDEX idx_categories_media_popular ON categories (media_type, story_count DESC, name)
    WHERE kind = 'media' AND merged_into IS NULL;
CREATE INDEX idx_categories_media_popular_public ON categories (media_type, public_story_count DESC, name)
    WHERE kind = 'media' AND merged_into IS NULL;
CREATE INDEX idx_categories_media_letter ON categories (media_type, first_letter, name)
    WHERE kind = 'media' AND merged_into IS NULL;
CREATE INDEX idx_categories_media_letter_popular ON categories (media_type, first_letter, story_count DESC, name)
    WHERE kind = 'media' AND merged_into IS NULL;
CREATE INDEX idx_categories_media_letter_popular_public ON categories (media_type, first_letter, public_story_count DESC, name)
    WHERE kind = 'media' AND merged_into IS NULL;

CREATE INDEX idx_fanfic_categories_updated ON fanfic_categories (category_id, updated_at DESC, fanfic_id);
CREATE INDEX idx_fanfic_categories_published ON fanfic_categories (category_id, published_at DESC NULLS LAST, updated_at DESC, fanfic_id);
CREATE INDEX idx_fanfic_categories_views ON fanfic_categories (category_id, view_count DESC, updated_at DESC, fanfic_id);
CREATE INDEX idx_fanfic_categories_words ON fanfic_categories (category_id, word_count DESC, updated_at DESC, fanfic_id);
DROP INDEX idx_fanfic_categories_category_id;
CREATE INDEX idx_fanfic_categories_second ON fanfic_categories (fanfic_id) WHERE position = 1;

CREATE INDEX idx_fanfics_words ON fanfics (word_count DESC, updated_at DESC, id);

-- +goose Down
DROP INDEX idx_fanfics_words;

DROP INDEX idx_fanfic_categories_second;

CREATE INDEX idx_fanfic_categories_category_id ON fanfic_categories (category_id);
DROP INDEX idx_fanfic_categories_words;
DROP INDEX idx_fanfic_categories_views;
DROP INDEX idx_fanfic_categories_published;
DROP INDEX idx_fanfic_categories_updated;

DROP INDEX idx_categories_media_letter_popular_public;
DROP INDEX idx_categories_media_letter_popular;
DROP INDEX idx_categories_media_letter;
DROP INDEX idx_categories_media_popular_public;
DROP INDEX idx_categories_media_popular;

DROP TRIGGER fanfics_recount_categories_delete ON fanfics;
DROP TRIGGER fanfics_recount_categories_update ON fanfics;
DROP FUNCTION fanfics_recount_categories();

DROP TRIGGER fanfic_categories_moved ON fanfic_categories;
DROP FUNCTION fanfic_categories_recount();

DROP TRIGGER fanfic_categories_removed ON fanfic_categories;
DROP TRIGGER fanfic_categories_added ON fanfic_categories;
DROP FUNCTION fanfic_categories_count();

DROP TRIGGER fanfics_keep_sort_keys ON fanfics;
DROP FUNCTION fanfics_keep_sort_keys();

DROP TRIGGER fanfic_categories_copy_sort_keys ON fanfic_categories;
DROP FUNCTION fanfic_categories_copy_sort_keys();

ALTER TABLE fanfic_categories
    DROP COLUMN word_count,
    DROP COLUMN view_count,
    DROP COLUMN published_at,
    DROP COLUMN updated_at;

DROP TABLE category_totals;

ALTER TABLE categories
    DROP COLUMN first_letter,
    DROP COLUMN public_story_count,
    DROP COLUMN story_count;
