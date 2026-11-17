-- +goose Up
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

-- +goose Down
DROP TRIGGER fanfics_count_tags_update ON fanfics;
DROP TRIGGER fanfics_count_tags_delete ON fanfics;
DROP TRIGGER fanfic_tags_renamed ON fanfic_tags;
DROP TRIGGER fanfic_tags_removed ON fanfic_tags;
DROP TRIGGER fanfic_tags_added ON fanfic_tags;

DROP FUNCTION fanfics_count_tags();
DROP FUNCTION fanfic_tags_recount();
DROP FUNCTION fanfic_tags_count();

DROP TABLE fanfic_tag_counts;
