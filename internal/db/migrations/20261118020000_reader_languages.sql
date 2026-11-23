-- +goose Up
ALTER TABLE users
    ADD COLUMN default_language TEXT NOT NULL DEFAULT '',
    ADD COLUMN story_languages TEXT[] NOT NULL DEFAULT '{}';

CREATE TABLE category_language_counts (
    category_id UUID NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    language TEXT NOT NULL REFERENCES languages(code),
    story_count INTEGER NOT NULL DEFAULT 0,
    public_story_count INTEGER NOT NULL DEFAULT 0,
    mature_story_count INTEGER NOT NULL DEFAULT 0,
    mature_public_story_count INTEGER NOT NULL DEFAULT 0,
    not_rated_story_count INTEGER NOT NULL DEFAULT 0,
    not_rated_public_story_count INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (category_id, language)
);

INSERT INTO category_language_counts (category_id, language, story_count, public_story_count, mature_story_count,
                                      mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
SELECT fc.category_id, f.language,
       COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen')),
       COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public'),
       COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit')),
       COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public'),
       COUNT(*) FILTER (WHERE f.rating = 'not_rated'),
       COUNT(*) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public')
FROM fanfic_categories fc
JOIN fanfics f ON f.id = fc.fanfic_id
WHERE f.status <> 'draft'
GROUP BY fc.category_id, f.language;

-- +goose StatementBegin
CREATE FUNCTION reader_sees_story(author UUID, rating TEXT, language TEXT, reader UUID, hides_mature BOOLEAN, languages TEXT[]) RETURNS BOOLEAN AS $$
    SELECT author = reader
        OR ((NOT hides_mature OR rating NOT IN ('mature', 'explicit'))
            AND (cardinality(languages) = 0 OR language = ANY(languages)))
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION category_stories(category_id UUID, reader UUID, hides_mature BOOLEAN, languages TEXT[])
RETURNS TABLE (shown BIGINT, hidden BIGINT) AS $$
    SELECT counted.shown, counted.everything - counted.shown
    FROM (
        SELECT CASE WHEN reader = '00000000-0000-0000-0000-000000000000'::uuid THEN n.public_story_count
                    WHEN hides_mature THEN n.story_count + n.not_rated_story_count
                    ELSE n.story_count + n.mature_story_count + n.not_rated_story_count
               END AS shown,
               CASE WHEN reader = '00000000-0000-0000-0000-000000000000'::uuid
                        THEN c.public_story_count + c.mature_public_story_count + c.not_rated_public_story_count
                    ELSE c.story_count + c.mature_story_count + c.not_rated_story_count
               END AS everything
        FROM public.categories c
        CROSS JOIN LATERAL (
            SELECT c.story_count::bigint AS story_count, c.public_story_count::bigint AS public_story_count,
                   c.mature_story_count::bigint AS mature_story_count, c.not_rated_story_count::bigint AS not_rated_story_count
            WHERE cardinality(languages) = 0
            UNION ALL
            SELECT COALESCE(SUM(l.story_count), 0), COALESCE(SUM(l.public_story_count), 0),
                   COALESCE(SUM(l.mature_story_count), 0), COALESCE(SUM(l.not_rated_story_count), 0)
            FROM public.category_language_counts l
            WHERE l.category_id = c.id AND l.language = ANY(languages)
            HAVING cardinality(languages) > 0
        ) n
        WHERE c.id = category_id
    ) counted
$$ LANGUAGE sql STABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_count() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    PERFORM 1 FROM categories c WHERE c.id IN (SELECT changed.category_id FROM changed) ORDER BY c.id FOR NO KEY UPDATE;

    UPDATE categories c
    SET story_count = c.story_count + direction * counted.stories,
        public_story_count = c.public_story_count + direction * counted.public_stories,
        mature_story_count = c.mature_story_count + direction * counted.mature_stories,
        mature_public_story_count = c.mature_public_story_count + direction * counted.mature_public_stories,
        not_rated_story_count = c.not_rated_story_count + direction * counted.not_rated_stories,
        not_rated_public_story_count = c.not_rated_public_story_count + direction * counted.not_rated_public_stories
    FROM (
        SELECT x.category_id,
               COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen'))::int AS stories,
               COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public')::int AS public_stories,
               COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit'))::int AS mature_stories,
               COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public')::int AS mature_public_stories,
               COUNT(*) FILTER (WHERE f.rating = 'not_rated')::int AS not_rated_stories,
               COUNT(*) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public')::int AS not_rated_public_stories
        FROM changed x
        JOIN fanfics f ON f.id = x.fanfic_id
        WHERE f.status <> 'draft'
        GROUP BY x.category_id
    ) counted
    WHERE c.id = counted.category_id;

    INSERT INTO category_language_counts AS l (category_id, language, story_count, public_story_count, mature_story_count,
                                               mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
    SELECT x.category_id, f.language,
           direction * COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen')),
           direction * COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public'),
           direction * COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit')),
           direction * COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public'),
           direction * COUNT(*) FILTER (WHERE f.rating = 'not_rated'),
           direction * COUNT(*) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public')
    FROM changed x
    JOIN fanfics f ON f.id = x.fanfic_id
    JOIN categories c ON c.id = x.category_id
    WHERE f.status <> 'draft'
    GROUP BY x.category_id, f.language
    ON CONFLICT (category_id, language) DO UPDATE
    SET story_count = l.story_count + EXCLUDED.story_count,
        public_story_count = l.public_story_count + EXCLUDED.public_story_count,
        mature_story_count = l.mature_story_count + EXCLUDED.mature_story_count,
        mature_public_story_count = l.mature_public_story_count + EXCLUDED.mature_public_story_count,
        not_rated_story_count = l.not_rated_story_count + EXCLUDED.not_rated_story_count,
        not_rated_public_story_count = l.not_rated_public_story_count + EXCLUDED.not_rated_public_story_count;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_recount() RETURNS TRIGGER AS $$
BEGIN
    IF NOT EXISTS (SELECT category_id, fanfic_id FROM after_rows EXCEPT SELECT category_id, fanfic_id FROM before_rows)
       AND NOT EXISTS (SELECT category_id, fanfic_id FROM before_rows EXCEPT SELECT category_id, fanfic_id FROM after_rows) THEN
        RETURN NULL;
    END IF;

    PERFORM 1 FROM categories c
    WHERE c.id IN (
        SELECT moved.category_id
        FROM (
            SELECT category_id, fanfic_id FROM after_rows
            EXCEPT
            SELECT category_id, fanfic_id FROM before_rows
            UNION ALL
            (SELECT category_id, fanfic_id FROM before_rows
             EXCEPT
             SELECT category_id, fanfic_id FROM after_rows)
        ) moved
    )
    ORDER BY c.id FOR NO KEY UPDATE;

    UPDATE categories c
    SET story_count = c.story_count + counted.stories,
        public_story_count = c.public_story_count + counted.public_stories,
        mature_story_count = c.mature_story_count + counted.mature_stories,
        mature_public_story_count = c.mature_public_story_count + counted.mature_public_stories,
        not_rated_story_count = c.not_rated_story_count + counted.not_rated_stories,
        not_rated_public_story_count = c.not_rated_public_story_count + counted.not_rated_public_stories
    FROM (
        SELECT moved.category_id,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen')), 0)::int AS stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public'), 0)::int AS public_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit')), 0)::int AS mature_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public'), 0)::int AS mature_public_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating = 'not_rated'), 0)::int AS not_rated_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public'), 0)::int AS not_rated_public_stories
        FROM (
            SELECT category_id, fanfic_id, 1 AS direction FROM after_rows
            UNION ALL
            SELECT category_id, fanfic_id, -1 FROM before_rows
        ) moved
        JOIN fanfics f ON f.id = moved.fanfic_id
        WHERE f.status <> 'draft'
        GROUP BY moved.category_id
    ) counted
    WHERE c.id = counted.category_id
      AND (counted.stories <> 0 OR counted.public_stories <> 0 OR counted.mature_stories <> 0
           OR counted.mature_public_stories <> 0 OR counted.not_rated_stories <> 0 OR counted.not_rated_public_stories <> 0);

    INSERT INTO category_language_counts AS l (category_id, language, story_count, public_story_count, mature_story_count,
                                               mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
    SELECT moved.category_id, f.language,
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen')), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public'), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit')), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public'), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating = 'not_rated'), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public'), 0)
    FROM (
        SELECT category_id, fanfic_id, 1 AS direction FROM after_rows
        UNION ALL
        SELECT category_id, fanfic_id, -1 FROM before_rows
    ) moved
    JOIN fanfics f ON f.id = moved.fanfic_id
    JOIN categories c ON c.id = moved.category_id
    WHERE f.status <> 'draft'
    GROUP BY moved.category_id, f.language
    HAVING SUM(moved.direction) <> 0
    ON CONFLICT (category_id, language) DO UPDATE
    SET story_count = l.story_count + EXCLUDED.story_count,
        public_story_count = l.public_story_count + EXCLUDED.public_story_count,
        mature_story_count = l.mature_story_count + EXCLUDED.mature_story_count,
        mature_public_story_count = l.mature_public_story_count + EXCLUDED.mature_public_story_count,
        not_rated_story_count = l.not_rated_story_count + EXCLUDED.not_rated_story_count,
        not_rated_public_story_count = l.not_rated_public_story_count + EXCLUDED.not_rated_public_story_count;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfics_recount_categories() RETURNS TRIGGER AS $$
DECLARE
    was_live BOOLEAN := OLD.status <> 'draft';
    was_public BOOLEAN := OLD.visibility = 'public';
    was_safe BOOLEAN := OLD.rating IN ('general', 'teen');
    was_mature BOOLEAN := OLD.rating IN ('mature', 'explicit');
    was_not_rated BOOLEAN := OLD.rating = 'not_rated';
    is_live BOOLEAN := false;
    is_public BOOLEAN := false;
    is_safe BOOLEAN := false;
    is_mature BOOLEAN := false;
    is_not_rated BOOLEAN := false;
    new_language TEXT := OLD.language;
    stories INTEGER;
    public_stories INTEGER;
    mature_stories INTEGER;
    mature_public_stories INTEGER;
    not_rated_stories INTEGER;
    not_rated_public_stories INTEGER;
BEGIN
    IF TG_OP <> 'DELETE' THEN
        is_live := NEW.status <> 'draft';
        is_public := NEW.visibility = 'public';
        is_safe := NEW.rating IN ('general', 'teen');
        is_mature := NEW.rating IN ('mature', 'explicit');
        is_not_rated := NEW.rating = 'not_rated';
        new_language := NEW.language;
    END IF;

    stories := (is_live AND is_safe)::int - (was_live AND was_safe)::int;
    public_stories := (is_live AND is_safe AND is_public)::int - (was_live AND was_safe AND was_public)::int;
    mature_stories := (is_live AND is_mature)::int - (was_live AND was_mature)::int;
    mature_public_stories := (is_live AND is_mature AND is_public)::int - (was_live AND was_mature AND was_public)::int;
    not_rated_stories := (is_live AND is_not_rated)::int - (was_live AND was_not_rated)::int;
    not_rated_public_stories := (is_live AND is_not_rated AND is_public)::int - (was_live AND was_not_rated AND was_public)::int;

    IF stories <> 0 OR public_stories <> 0 OR mature_stories <> 0 OR mature_public_stories <> 0
        OR not_rated_stories <> 0 OR not_rated_public_stories <> 0
        OR (new_language <> OLD.language AND (was_live OR is_live)) THEN
        PERFORM 1 FROM categories c
        WHERE c.id IN (SELECT fc.category_id FROM fanfic_categories fc WHERE fc.fanfic_id = OLD.id)
        ORDER BY c.id FOR NO KEY UPDATE;

        UPDATE categories c
        SET story_count = c.story_count + stories,
            public_story_count = c.public_story_count + public_stories,
            mature_story_count = c.mature_story_count + mature_stories,
            mature_public_story_count = c.mature_public_story_count + mature_public_stories,
            not_rated_story_count = c.not_rated_story_count + not_rated_stories,
            not_rated_public_story_count = c.not_rated_public_story_count + not_rated_public_stories
        FROM fanfic_categories fc
        WHERE fc.fanfic_id = OLD.id AND c.id = fc.category_id
          AND (stories <> 0 OR public_stories <> 0 OR mature_stories <> 0 OR mature_public_stories <> 0
               OR not_rated_stories <> 0 OR not_rated_public_stories <> 0);

        INSERT INTO category_language_counts AS l (category_id, language, story_count, public_story_count, mature_story_count,
                                                   mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
        SELECT fc.category_id, moved.language, SUM(moved.stories), SUM(moved.public_stories), SUM(moved.mature_stories),
               SUM(moved.mature_public_stories), SUM(moved.not_rated_stories), SUM(moved.not_rated_public_stories)
        FROM fanfic_categories fc
        CROSS JOIN (
            SELECT OLD.language AS language,
                   -(was_live AND was_safe)::int AS stories, -(was_live AND was_safe AND was_public)::int AS public_stories,
                   -(was_live AND was_mature)::int AS mature_stories, -(was_live AND was_mature AND was_public)::int AS mature_public_stories,
                   -(was_live AND was_not_rated)::int AS not_rated_stories, -(was_live AND was_not_rated AND was_public)::int AS not_rated_public_stories
            WHERE was_live
            UNION ALL
            SELECT new_language,
                   (is_live AND is_safe)::int, (is_live AND is_safe AND is_public)::int,
                   (is_live AND is_mature)::int, (is_live AND is_mature AND is_public)::int,
                   (is_live AND is_not_rated)::int, (is_live AND is_not_rated AND is_public)::int
            WHERE is_live
        ) moved
        WHERE fc.fanfic_id = OLD.id
        GROUP BY fc.category_id, moved.language
        ON CONFLICT (category_id, language) DO UPDATE
        SET story_count = l.story_count + EXCLUDED.story_count,
            public_story_count = l.public_story_count + EXCLUDED.public_story_count,
            mature_story_count = l.mature_story_count + EXCLUDED.mature_story_count,
            mature_public_story_count = l.mature_public_story_count + EXCLUDED.mature_public_story_count,
            not_rated_story_count = l.not_rated_story_count + EXCLUDED.not_rated_story_count,
            not_rated_public_story_count = l.not_rated_public_story_count + EXCLUDED.not_rated_public_story_count;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER fanfics_recount_categories_update ON fanfics;
CREATE TRIGGER fanfics_recount_categories_update
    AFTER UPDATE OF status, visibility, rating, language ON fanfics
    FOR EACH ROW EXECUTE FUNCTION fanfics_recount_categories();

-- +goose Down
DROP TRIGGER fanfics_recount_categories_update ON fanfics;
CREATE TRIGGER fanfics_recount_categories_update
    AFTER UPDATE OF status, visibility, rating ON fanfics
    FOR EACH ROW EXECUTE FUNCTION fanfics_recount_categories();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfics_recount_categories() RETURNS TRIGGER AS $$
DECLARE
    was_live BOOLEAN := OLD.status <> 'draft';
    was_public BOOLEAN := OLD.visibility = 'public';
    was_safe BOOLEAN := OLD.rating IN ('general', 'teen');
    was_mature BOOLEAN := OLD.rating IN ('mature', 'explicit');
    was_not_rated BOOLEAN := OLD.rating = 'not_rated';
    is_live BOOLEAN := false;
    is_public BOOLEAN := false;
    is_safe BOOLEAN := false;
    is_mature BOOLEAN := false;
    is_not_rated BOOLEAN := false;
    stories INTEGER;
    public_stories INTEGER;
    mature_stories INTEGER;
    mature_public_stories INTEGER;
    not_rated_stories INTEGER;
    not_rated_public_stories INTEGER;
BEGIN
    IF TG_OP <> 'DELETE' THEN
        is_live := NEW.status <> 'draft';
        is_public := NEW.visibility = 'public';
        is_safe := NEW.rating IN ('general', 'teen');
        is_mature := NEW.rating IN ('mature', 'explicit');
        is_not_rated := NEW.rating = 'not_rated';
    END IF;

    stories := (is_live AND is_safe)::int - (was_live AND was_safe)::int;
    public_stories := (is_live AND is_safe AND is_public)::int - (was_live AND was_safe AND was_public)::int;
    mature_stories := (is_live AND is_mature)::int - (was_live AND was_mature)::int;
    mature_public_stories := (is_live AND is_mature AND is_public)::int - (was_live AND was_mature AND was_public)::int;
    not_rated_stories := (is_live AND is_not_rated)::int - (was_live AND was_not_rated)::int;
    not_rated_public_stories := (is_live AND is_not_rated AND is_public)::int - (was_live AND was_not_rated AND was_public)::int;

    IF stories <> 0 OR public_stories <> 0 OR mature_stories <> 0 OR mature_public_stories <> 0
        OR not_rated_stories <> 0 OR not_rated_public_stories <> 0 THEN
        PERFORM 1 FROM categories c
        WHERE c.id IN (SELECT fc.category_id FROM fanfic_categories fc WHERE fc.fanfic_id = OLD.id)
        ORDER BY c.id FOR NO KEY UPDATE;

        UPDATE categories c
        SET story_count = c.story_count + stories,
            public_story_count = c.public_story_count + public_stories,
            mature_story_count = c.mature_story_count + mature_stories,
            mature_public_story_count = c.mature_public_story_count + mature_public_stories,
            not_rated_story_count = c.not_rated_story_count + not_rated_stories,
            not_rated_public_story_count = c.not_rated_public_story_count + not_rated_public_stories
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

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_recount() RETURNS TRIGGER AS $$
BEGIN
    IF NOT EXISTS (SELECT category_id, fanfic_id FROM after_rows EXCEPT SELECT category_id, fanfic_id FROM before_rows)
       AND NOT EXISTS (SELECT category_id, fanfic_id FROM before_rows EXCEPT SELECT category_id, fanfic_id FROM after_rows) THEN
        RETURN NULL;
    END IF;

    PERFORM 1 FROM categories c
    WHERE c.id IN (
        SELECT moved.category_id
        FROM (
            SELECT category_id, fanfic_id FROM after_rows
            EXCEPT
            SELECT category_id, fanfic_id FROM before_rows
            UNION ALL
            (SELECT category_id, fanfic_id FROM before_rows
             EXCEPT
             SELECT category_id, fanfic_id FROM after_rows)
        ) moved
    )
    ORDER BY c.id FOR NO KEY UPDATE;

    UPDATE categories c
    SET story_count = c.story_count + counted.stories,
        public_story_count = c.public_story_count + counted.public_stories,
        mature_story_count = c.mature_story_count + counted.mature_stories,
        mature_public_story_count = c.mature_public_story_count + counted.mature_public_stories,
        not_rated_story_count = c.not_rated_story_count + counted.not_rated_stories,
        not_rated_public_story_count = c.not_rated_public_story_count + counted.not_rated_public_stories
    FROM (
        SELECT moved.category_id,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen')), 0)::int AS stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public'), 0)::int AS public_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit')), 0)::int AS mature_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public'), 0)::int AS mature_public_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating = 'not_rated'), 0)::int AS not_rated_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public'), 0)::int AS not_rated_public_stories
        FROM (
            SELECT category_id, fanfic_id, 1 AS direction FROM after_rows
            UNION ALL
            SELECT category_id, fanfic_id, -1 FROM before_rows
        ) moved
        JOIN fanfics f ON f.id = moved.fanfic_id
        WHERE f.status <> 'draft'
        GROUP BY moved.category_id
    ) counted
    WHERE c.id = counted.category_id
      AND (counted.stories <> 0 OR counted.public_stories <> 0 OR counted.mature_stories <> 0
           OR counted.mature_public_stories <> 0 OR counted.not_rated_stories <> 0 OR counted.not_rated_public_stories <> 0);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_count() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    PERFORM 1 FROM categories c WHERE c.id IN (SELECT changed.category_id FROM changed) ORDER BY c.id FOR NO KEY UPDATE;

    UPDATE categories c
    SET story_count = c.story_count + direction * counted.stories,
        public_story_count = c.public_story_count + direction * counted.public_stories,
        mature_story_count = c.mature_story_count + direction * counted.mature_stories,
        mature_public_story_count = c.mature_public_story_count + direction * counted.mature_public_stories,
        not_rated_story_count = c.not_rated_story_count + direction * counted.not_rated_stories,
        not_rated_public_story_count = c.not_rated_public_story_count + direction * counted.not_rated_public_stories
    FROM (
        SELECT x.category_id,
               COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen'))::int AS stories,
               COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public')::int AS public_stories,
               COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit'))::int AS mature_stories,
               COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public')::int AS mature_public_stories,
               COUNT(*) FILTER (WHERE f.rating = 'not_rated')::int AS not_rated_stories,
               COUNT(*) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public')::int AS not_rated_public_stories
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

DROP FUNCTION category_stories(UUID, UUID, BOOLEAN, TEXT[]);
DROP FUNCTION reader_sees_story(UUID, TEXT, TEXT, UUID, BOOLEAN, TEXT[]);
DROP TABLE category_language_counts;

ALTER TABLE users DROP COLUMN story_languages, DROP COLUMN default_language;
