-- +goose Up
ALTER TABLE fanfics
    DROP CONSTRAINT fanfics_visibility_check,
    ADD CONSTRAINT fanfics_visibility_check CHECK (visibility IN ('public', 'registered', 'unlisted')),
    ADD COLUMN anonymous BOOLEAN NOT NULL DEFAULT FALSE;

CREATE OR REPLACE VIEW fanfic_chapter_authors AS
SELECT ch.id, f.user_id, f.anonymous
FROM fanfic_chapters ch
JOIN fanfics f ON f.id = ch.fanfic_id;

-- +goose StatementBegin
CREATE FUNCTION story_listed(author UUID, visibility TEXT, reader UUID) RETURNS BOOLEAN AS $$
    SELECT visibility <> 'unlisted' OR author = reader
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION story_tally(status TEXT, author_hidden BOOLEAN, rating TEXT, visibility TEXT, direction INTEGER)
RETURNS TABLE (story_count INTEGER, public_story_count INTEGER, mature_story_count INTEGER,
               mature_public_story_count INTEGER, not_rated_story_count INTEGER, not_rated_public_story_count INTEGER) AS $$
    SELECT direction * (rating IN ('general', 'teen'))::int,
           direction * (rating IN ('general', 'teen') AND visibility = 'public')::int,
           direction * (rating IN ('mature', 'explicit'))::int,
           direction * (rating IN ('mature', 'explicit') AND visibility = 'public')::int,
           direction * (rating = 'not_rated')::int,
           direction * (rating = 'not_rated' AND visibility = 'public')::int
    WHERE status <> 'draft' AND NOT author_hidden AND visibility <> 'unlisted'
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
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
        WHERE f.status <> 'draft' AND NOT f.author_hidden AND f.visibility <> 'unlisted'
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
    WHERE f.status <> 'draft' AND NOT f.author_hidden AND f.visibility <> 'unlisted'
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
        WHERE f.status <> 'draft' AND NOT f.author_hidden AND f.visibility <> 'unlisted'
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
    WHERE f.status <> 'draft' AND NOT f.author_hidden AND f.visibility <> 'unlisted'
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
    was_live BOOLEAN := OLD.status <> 'draft' AND NOT OLD.author_hidden AND OLD.visibility <> 'unlisted';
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
        is_live := NEW.status <> 'draft' AND NOT NEW.author_hidden AND NEW.visibility <> 'unlisted';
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

-- +goose Down
UPDATE fanfics SET visibility = 'registered' WHERE visibility = 'unlisted';

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfics_recount_categories() RETURNS TRIGGER AS $$
DECLARE
    was_live BOOLEAN := OLD.status <> 'draft' AND NOT OLD.author_hidden;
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
        is_live := NEW.status <> 'draft' AND NOT NEW.author_hidden;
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
        WHERE f.status <> 'draft' AND NOT f.author_hidden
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
    WHERE f.status <> 'draft' AND NOT f.author_hidden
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
        WHERE f.status <> 'draft' AND NOT f.author_hidden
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
    WHERE f.status <> 'draft' AND NOT f.author_hidden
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
CREATE OR REPLACE FUNCTION story_tally(status TEXT, author_hidden BOOLEAN, rating TEXT, visibility TEXT, direction INTEGER)
RETURNS TABLE (story_count INTEGER, public_story_count INTEGER, mature_story_count INTEGER,
               mature_public_story_count INTEGER, not_rated_story_count INTEGER, not_rated_public_story_count INTEGER) AS $$
    SELECT direction * (rating IN ('general', 'teen'))::int,
           direction * (rating IN ('general', 'teen') AND visibility = 'public')::int,
           direction * (rating IN ('mature', 'explicit'))::int,
           direction * (rating IN ('mature', 'explicit') AND visibility = 'public')::int,
           direction * (rating = 'not_rated')::int,
           direction * (rating = 'not_rated' AND visibility = 'public')::int
    WHERE status <> 'draft' AND NOT author_hidden
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

DROP FUNCTION story_listed(UUID, TEXT, UUID);

DROP VIEW fanfic_chapter_authors;
CREATE VIEW fanfic_chapter_authors AS
SELECT ch.id, f.user_id
FROM fanfic_chapters ch
JOIN fanfics f ON f.id = ch.fanfic_id;

ALTER TABLE fanfics
    DROP COLUMN anonymous,
    DROP CONSTRAINT fanfics_visibility_check,
    ADD CONSTRAINT fanfics_visibility_check CHECK (visibility IN ('public', 'registered'));
