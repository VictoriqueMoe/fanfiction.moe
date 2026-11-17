-- +goose Up
DROP TRIGGER fanfics_count_tags_update ON fanfics;
DROP TRIGGER fanfics_count_tags_delete ON fanfics;
DROP FUNCTION fanfics_count_tags();

CREATE TABLE tags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name CITEXT NOT NULL UNIQUE CHECK (btrim(name::text) <> ''),
    story_count INTEGER NOT NULL DEFAULT 0,
    unhidden_story_count INTEGER NOT NULL DEFAULT 0,
    search_vector tsvector GENERATED ALWAYS AS (to_tsvector('simple_unaccent', coalesce(name::text, ''))) STORED,
    unspaced_vector tsvector GENERATED ALWAYS AS (unspaced_vector(name::text)) STORED
);

INSERT INTO tags (name)
SELECT DISTINCT ON (ft.tag) ft.tag::text
FROM fanfic_tags ft
JOIN fanfics f ON f.id = ft.fanfic_id
ORDER BY ft.tag, f.created_at, f.id;

ALTER TABLE fanfic_tags RENAME TO fanfic_tags_before_tags;
ALTER INDEX fanfic_tags_pkey RENAME TO fanfic_tags_before_tags_pkey;
ALTER INDEX idx_fanfic_tags_tag RENAME TO idx_fanfic_tags_before_tags_tag;

CREATE TABLE fanfic_tags (
    fanfic_id UUID NOT NULL REFERENCES fanfics(id) ON DELETE CASCADE,
    tag_id UUID NOT NULL REFERENCES tags(id),
    PRIMARY KEY (fanfic_id, tag_id)
);

INSERT INTO fanfic_tags (fanfic_id, tag_id)
SELECT old.fanfic_id, t.id
FROM fanfic_tags_before_tags old
JOIN tags t ON t.name = old.tag;

DROP TABLE fanfic_tags_before_tags;
DROP FUNCTION fanfic_tags_recount();
DROP FUNCTION fanfic_tags_count();
DROP TABLE fanfic_tag_counts;

CREATE INDEX idx_fanfic_tags_tag ON fanfic_tags (tag_id);

UPDATE tags t
SET story_count = counted.stories,
    unhidden_story_count = counted.unhidden
FROM (
    SELECT ft.tag_id,
           COUNT(*)::int AS stories,
           COUNT(*) FILTER (WHERE f.rating NOT IN ('mature', 'explicit'))::int AS unhidden
    FROM fanfic_tags ft
    JOIN fanfics f ON f.id = ft.fanfic_id
    WHERE f.status <> 'draft'
    GROUP BY ft.tag_id
) counted
WHERE t.id = counted.tag_id;

CREATE INDEX idx_tags_search_vector ON tags USING GIN (search_vector) WITH (fastupdate = off);
CREATE INDEX idx_tags_unspaced_vector ON tags USING GIN (unspaced_vector) WITH (fastupdate = off);

-- +goose StatementBegin
CREATE FUNCTION tags_count_links() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    PERFORM 1 FROM tags t WHERE t.id IN (SELECT changed.tag_id FROM changed) ORDER BY t.name FOR NO KEY UPDATE;

    UPDATE tags t
    SET story_count = t.story_count + direction * counted.stories,
        unhidden_story_count = t.unhidden_story_count + direction * counted.unhidden
    FROM (
        SELECT x.tag_id,
               COUNT(*)::int AS stories,
               COUNT(*) FILTER (WHERE f.rating NOT IN ('mature', 'explicit'))::int AS unhidden
        FROM changed x
        JOIN fanfics f ON f.id = x.fanfic_id
        WHERE f.status <> 'draft'
        GROUP BY x.tag_id
    ) counted
    WHERE t.id = counted.tag_id;

    IF direction < 0 THEN
        DELETE FROM tags t
        WHERE t.id IN (SELECT changed.tag_id FROM changed)
          AND NOT EXISTS (SELECT 1 FROM fanfic_tags ft WHERE ft.tag_id = t.id);
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION tags_recount_links() RETURNS TRIGGER AS $$
BEGIN
    PERFORM 1 FROM tags t
    WHERE t.id IN (SELECT before_rows.tag_id FROM before_rows UNION SELECT after_rows.tag_id FROM after_rows)
    ORDER BY t.name FOR NO KEY UPDATE;

    UPDATE tags t
    SET story_count = t.story_count + counted.stories,
        unhidden_story_count = t.unhidden_story_count + counted.unhidden
    FROM (
        SELECT moved.tag_id,
               SUM(moved.direction)::int AS stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating NOT IN ('mature', 'explicit')), 0)::int AS unhidden
        FROM (
            SELECT tag_id, fanfic_id, 1 AS direction FROM after_rows
            UNION ALL
            SELECT tag_id, fanfic_id, -1 FROM before_rows
        ) moved
        JOIN fanfics f ON f.id = moved.fanfic_id
        WHERE f.status <> 'draft'
        GROUP BY moved.tag_id
        HAVING SUM(moved.direction) <> 0
    ) counted
    WHERE t.id = counted.tag_id;

    DELETE FROM tags t
    WHERE t.id IN (SELECT before_rows.tag_id FROM before_rows)
      AND NOT EXISTS (SELECT 1 FROM fanfic_tags ft WHERE ft.tag_id = t.id);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION fanfics_count_tags() RETURNS TRIGGER AS $$
DECLARE
    was_live BOOLEAN := OLD.status <> 'draft';
    was_unhidden BOOLEAN := OLD.status <> 'draft' AND OLD.rating NOT IN ('mature', 'explicit');
    is_live BOOLEAN;
    is_unhidden BOOLEAN;
    stories INTEGER;
    unhidden INTEGER;
BEGIN
    IF TG_OP = 'DELETE' THEN
        DELETE FROM fanfic_tags WHERE fanfic_id = OLD.id;
        RETURN OLD;
    END IF;

    is_live := NEW.status <> 'draft';
    is_unhidden := is_live AND NEW.rating NOT IN ('mature', 'explicit');
    stories := is_live::int - was_live::int;
    unhidden := is_unhidden::int - was_unhidden::int;

    IF stories <> 0 OR unhidden <> 0 THEN
        PERFORM 1 FROM tags t
        WHERE t.id IN (SELECT ft.tag_id FROM fanfic_tags ft WHERE ft.fanfic_id = NEW.id)
        ORDER BY t.name FOR NO KEY UPDATE;

        UPDATE tags t
        SET story_count = t.story_count + stories,
            unhidden_story_count = t.unhidden_story_count + unhidden
        FROM fanfic_tags ft
        WHERE ft.fanfic_id = NEW.id AND t.id = ft.tag_id;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER fanfic_tags_added
    AFTER INSERT ON fanfic_tags
    REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION tags_count_links('1');

CREATE TRIGGER fanfic_tags_removed
    AFTER DELETE ON fanfic_tags
    REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION tags_count_links('-1');

CREATE TRIGGER fanfic_tags_moved
    AFTER UPDATE ON fanfic_tags
    REFERENCING OLD TABLE AS before_rows NEW TABLE AS after_rows
    FOR EACH STATEMENT EXECUTE FUNCTION tags_recount_links();

CREATE TRIGGER fanfics_count_tags_delete
    BEFORE DELETE ON fanfics
    FOR EACH ROW EXECUTE FUNCTION fanfics_count_tags();

CREATE TRIGGER fanfics_count_tags_update
    AFTER UPDATE OF status, rating ON fanfics
    FOR EACH ROW
    WHEN (OLD.status IS DISTINCT FROM NEW.status OR OLD.rating IS DISTINCT FROM NEW.rating)
    EXECUTE FUNCTION fanfics_count_tags();

-- +goose Down
DROP TRIGGER fanfics_count_tags_update ON fanfics;
DROP TRIGGER fanfics_count_tags_delete ON fanfics;
DROP TRIGGER fanfic_tags_moved ON fanfic_tags;
DROP TRIGGER fanfic_tags_removed ON fanfic_tags;
DROP TRIGGER fanfic_tags_added ON fanfic_tags;
DROP FUNCTION fanfics_count_tags();
DROP FUNCTION tags_recount_links();
DROP FUNCTION tags_count_links();

ALTER TABLE fanfic_tags RENAME TO fanfic_tags_with_ids;
ALTER INDEX fanfic_tags_pkey RENAME TO fanfic_tags_with_ids_pkey;
DROP INDEX idx_fanfic_tags_tag;

CREATE TABLE fanfic_tags (
    fanfic_id UUID NOT NULL REFERENCES fanfics(id) ON DELETE CASCADE,
    tag CITEXT NOT NULL CHECK (btrim(tag::text) <> ''),
    search_vector tsvector GENERATED ALWAYS AS (to_tsvector('simple_unaccent', coalesce(tag::text, ''))) STORED,
    unspaced_vector tsvector GENERATED ALWAYS AS (unspaced_vector(tag::text)) STORED,
    PRIMARY KEY (fanfic_id, tag)
);

INSERT INTO fanfic_tags (fanfic_id, tag)
SELECT linked.fanfic_id, t.name
FROM fanfic_tags_with_ids linked
JOIN tags t ON t.id = linked.tag_id;

DROP TABLE fanfic_tags_with_ids;
DROP TABLE tags;

CREATE INDEX idx_fanfic_tags_tag ON fanfic_tags (tag);
CREATE INDEX idx_fanfic_tags_search_vector ON fanfic_tags USING GIN (search_vector) WITH (fastupdate = off);
CREATE INDEX idx_fanfic_tags_unspaced_vector ON fanfic_tags USING GIN (unspaced_vector) WITH (fastupdate = off);

CREATE TABLE fanfic_tag_counts (
    tag CITEXT PRIMARY KEY,
    story_count INTEGER NOT NULL DEFAULT 0,
    unhidden_story_count INTEGER NOT NULL DEFAULT 0,
    search_vector tsvector GENERATED ALWAYS AS (to_tsvector('simple_unaccent', coalesce(tag::text, ''))) STORED,
    unspaced_vector tsvector GENERATED ALWAYS AS (unspaced_vector(tag::text)) STORED
);

-- +goose StatementBegin
CREATE FUNCTION fanfic_tags_count() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    INSERT INTO fanfic_tag_counts AS t (tag, story_count, unhidden_story_count)
    SELECT x.tag,
           direction * COUNT(*),
           direction * COUNT(*) FILTER (WHERE f.rating NOT IN ('mature', 'explicit'))
    FROM changed x
    JOIN fanfics f ON f.id = x.fanfic_id
    WHERE f.status <> 'draft'
    GROUP BY x.tag
    ORDER BY x.tag
    ON CONFLICT (tag) DO UPDATE
    SET story_count = t.story_count + EXCLUDED.story_count,
        unhidden_story_count = t.unhidden_story_count + EXCLUDED.unhidden_story_count;

    DELETE FROM fanfic_tag_counts t
    WHERE t.story_count = 0 AND t.tag IN (SELECT changed.tag FROM changed);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION fanfic_tags_recount() RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO fanfic_tag_counts AS t (tag, story_count, unhidden_story_count)
    SELECT moved.tag,
           SUM(moved.direction),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating NOT IN ('mature', 'explicit')), 0)
    FROM (
        SELECT tag, fanfic_id, 1 AS direction FROM after_rows
        UNION ALL
        SELECT tag, fanfic_id, -1 FROM before_rows
    ) moved
    JOIN fanfics f ON f.id = moved.fanfic_id
    WHERE f.status <> 'draft'
    GROUP BY moved.tag
    ORDER BY moved.tag
    ON CONFLICT (tag) DO UPDATE
    SET story_count = t.story_count + EXCLUDED.story_count,
        unhidden_story_count = t.unhidden_story_count + EXCLUDED.unhidden_story_count;

    DELETE FROM fanfic_tag_counts t
    WHERE t.story_count = 0 AND t.tag IN (SELECT before_rows.tag FROM before_rows);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION fanfics_count_tags() RETURNS TRIGGER AS $$
DECLARE
    was_live BOOLEAN := OLD.status <> 'draft';
    was_unhidden BOOLEAN := OLD.status <> 'draft' AND OLD.rating NOT IN ('mature', 'explicit');
    is_live BOOLEAN := false;
    is_unhidden BOOLEAN := false;
    stories INTEGER;
    unhidden INTEGER;
BEGIN
    IF TG_OP <> 'DELETE' THEN
        is_live := NEW.status <> 'draft';
        is_unhidden := is_live AND NEW.rating NOT IN ('mature', 'explicit');
    END IF;

    stories := is_live::int - was_live::int;
    unhidden := is_unhidden::int - was_unhidden::int;

    IF stories <> 0 OR unhidden <> 0 THEN
        INSERT INTO fanfic_tag_counts AS t (tag, story_count, unhidden_story_count)
        SELECT ft.tag, stories, unhidden
        FROM fanfic_tags ft
        WHERE ft.fanfic_id = OLD.id
        ORDER BY ft.tag
        ON CONFLICT (tag) DO UPDATE
        SET story_count = t.story_count + EXCLUDED.story_count,
            unhidden_story_count = t.unhidden_story_count + EXCLUDED.unhidden_story_count;

        DELETE FROM fanfic_tag_counts t
        WHERE t.story_count = 0 AND t.tag IN (SELECT ft.tag FROM fanfic_tags ft WHERE ft.fanfic_id = OLD.id);
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

INSERT INTO fanfic_tag_counts (tag, story_count, unhidden_story_count)
SELECT ft.tag, COUNT(*), COUNT(*) FILTER (WHERE f.rating NOT IN ('mature', 'explicit'))
FROM fanfic_tags ft
JOIN fanfics f ON f.id = ft.fanfic_id
WHERE f.status <> 'draft'
GROUP BY ft.tag;

CREATE INDEX idx_fanfic_tag_counts_search_vector ON fanfic_tag_counts USING GIN (search_vector) WITH (fastupdate = off);
CREATE INDEX idx_fanfic_tag_counts_unspaced_vector ON fanfic_tag_counts USING GIN (unspaced_vector) WITH (fastupdate = off);

CREATE TRIGGER fanfic_tags_added
    AFTER INSERT ON fanfic_tags
    REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION fanfic_tags_count('1');

CREATE TRIGGER fanfic_tags_removed
    AFTER DELETE ON fanfic_tags
    REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION fanfic_tags_count('-1');

CREATE TRIGGER fanfic_tags_renamed
    AFTER UPDATE ON fanfic_tags
    REFERENCING OLD TABLE AS before_rows NEW TABLE AS after_rows
    FOR EACH STATEMENT EXECUTE FUNCTION fanfic_tags_recount();

CREATE TRIGGER fanfics_count_tags_delete
    BEFORE DELETE ON fanfics
    FOR EACH ROW EXECUTE FUNCTION fanfics_count_tags();

CREATE TRIGGER fanfics_count_tags_update
    AFTER UPDATE OF status, rating ON fanfics
    FOR EACH ROW
    WHEN (OLD.status IS DISTINCT FROM NEW.status OR OLD.rating IS DISTINCT FROM NEW.rating)
    EXECUTE FUNCTION fanfics_count_tags();
