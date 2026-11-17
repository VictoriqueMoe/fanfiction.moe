-- +goose Up
ALTER TABLE fanfic_categories ADD COLUMN language TEXT NOT NULL DEFAULT '';

UPDATE fanfic_categories fc
SET language = f.language
FROM fanfics f
WHERE f.id = fc.fanfic_id;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_copy_sort_keys() RETURNS TRIGGER AS $$
BEGIN
    SELECT f.updated_at, f.published_at, f.view_count, f.word_count, f.language
    INTO NEW.updated_at, NEW.published_at, NEW.view_count, NEW.word_count, NEW.language
    FROM fanfics f
    WHERE f.id = NEW.fanfic_id;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfics_keep_sort_keys() RETURNS TRIGGER AS $$
BEGIN
    UPDATE fanfic_categories
    SET updated_at = NEW.updated_at, published_at = NEW.published_at, view_count = NEW.view_count,
        word_count = NEW.word_count, language = NEW.language
    WHERE fanfic_id = NEW.id;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER fanfics_keep_sort_keys ON fanfics;

CREATE TRIGGER fanfics_keep_sort_keys
    AFTER UPDATE OF updated_at, published_at, view_count, word_count, language ON fanfics
    FOR EACH ROW
    WHEN (OLD.updated_at IS DISTINCT FROM NEW.updated_at
          OR OLD.published_at IS DISTINCT FROM NEW.published_at
          OR OLD.view_count IS DISTINCT FROM NEW.view_count
          OR OLD.word_count IS DISTINCT FROM NEW.word_count
          OR OLD.language IS DISTINCT FROM NEW.language)
    EXECUTE FUNCTION fanfics_keep_sort_keys();

CREATE INDEX idx_fanfic_categories_language ON fanfic_categories (category_id, language, updated_at DESC, fanfic_id);

-- +goose Down
DROP INDEX idx_fanfic_categories_language;

DROP TRIGGER fanfics_keep_sort_keys ON fanfics;

CREATE TRIGGER fanfics_keep_sort_keys
    AFTER UPDATE OF updated_at, published_at, view_count, word_count ON fanfics
    FOR EACH ROW
    WHEN (OLD.updated_at IS DISTINCT FROM NEW.updated_at
          OR OLD.published_at IS DISTINCT FROM NEW.published_at
          OR OLD.view_count IS DISTINCT FROM NEW.view_count
          OR OLD.word_count IS DISTINCT FROM NEW.word_count)
    EXECUTE FUNCTION fanfics_keep_sort_keys();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfics_keep_sort_keys() RETURNS TRIGGER AS $$
BEGIN
    UPDATE fanfic_categories
    SET updated_at = NEW.updated_at, published_at = NEW.published_at, view_count = NEW.view_count, word_count = NEW.word_count
    WHERE fanfic_id = NEW.id;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_copy_sort_keys() RETURNS TRIGGER AS $$
BEGIN
    SELECT f.updated_at, f.published_at, f.view_count, f.word_count
    INTO NEW.updated_at, NEW.published_at, NEW.view_count, NEW.word_count
    FROM fanfics f
    WHERE f.id = NEW.fanfic_id;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

ALTER TABLE fanfic_categories DROP COLUMN language;
