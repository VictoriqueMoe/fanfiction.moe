-- +goose Up
ALTER TABLE categories
    ADD COLUMN not_rated_story_count INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN not_rated_public_story_count INTEGER NOT NULL DEFAULT 0;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_count() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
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

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_recount() RETURNS TRIGGER AS $$
BEGIN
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
    WHERE c.id = counted.category_id;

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

UPDATE categories c
SET not_rated_story_count = COALESCE(counted.not_rated_stories, 0),
    not_rated_public_story_count = COALESCE(counted.not_rated_public_stories, 0)
FROM categories every
LEFT JOIN (
    SELECT fc.category_id,
           COUNT(*) AS not_rated_stories,
           COUNT(*) FILTER (WHERE f.visibility = 'public') AS not_rated_public_stories
    FROM fanfic_categories fc
    JOIN fanfics f ON f.id = fc.fanfic_id
    WHERE f.status <> 'draft' AND f.rating = 'not_rated'
    GROUP BY fc.category_id
) counted ON counted.category_id = every.id
WHERE c.id = every.id;

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_count() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    UPDATE categories c
    SET story_count = c.story_count + direction * counted.stories,
        public_story_count = c.public_story_count + direction * counted.public_stories,
        mature_story_count = c.mature_story_count + direction * counted.mature_stories,
        mature_public_story_count = c.mature_public_story_count + direction * counted.mature_public_stories
    FROM (
        SELECT x.category_id,
               COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen'))::int AS stories,
               COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public')::int AS public_stories,
               COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit'))::int AS mature_stories,
               COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public')::int AS mature_public_stories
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

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_recount() RETURNS TRIGGER AS $$
BEGIN
    UPDATE categories c
    SET story_count = c.story_count + counted.stories,
        public_story_count = c.public_story_count + counted.public_stories,
        mature_story_count = c.mature_story_count + counted.mature_stories,
        mature_public_story_count = c.mature_public_story_count + counted.mature_public_stories
    FROM (
        SELECT moved.category_id,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen')), 0)::int AS stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public'), 0)::int AS public_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit')), 0)::int AS mature_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public'), 0)::int AS mature_public_stories
        FROM (
            SELECT category_id, fanfic_id, 1 AS direction FROM after_rows
            UNION ALL
            SELECT category_id, fanfic_id, -1 FROM before_rows
        ) moved
        JOIN fanfics f ON f.id = moved.fanfic_id
        WHERE f.status <> 'draft'
        GROUP BY moved.category_id
    ) counted
    WHERE c.id = counted.category_id;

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
    is_live BOOLEAN := false;
    is_public BOOLEAN := false;
    is_safe BOOLEAN := false;
    is_mature BOOLEAN := false;
    stories INTEGER;
    public_stories INTEGER;
    mature_stories INTEGER;
    mature_public_stories INTEGER;
BEGIN
    IF TG_OP <> 'DELETE' THEN
        is_live := NEW.status <> 'draft';
        is_public := NEW.visibility = 'public';
        is_safe := NEW.rating IN ('general', 'teen');
        is_mature := NEW.rating IN ('mature', 'explicit');
    END IF;

    stories := (is_live AND is_safe)::int - (was_live AND was_safe)::int;
    public_stories := (is_live AND is_safe AND is_public)::int - (was_live AND was_safe AND was_public)::int;
    mature_stories := (is_live AND is_mature)::int - (was_live AND was_mature)::int;
    mature_public_stories := (is_live AND is_mature AND is_public)::int - (was_live AND was_mature AND was_public)::int;

    IF stories <> 0 OR public_stories <> 0 OR mature_stories <> 0 OR mature_public_stories <> 0 THEN
        UPDATE categories c
        SET story_count = c.story_count + stories,
            public_story_count = c.public_story_count + public_stories,
            mature_story_count = c.mature_story_count + mature_stories,
            mature_public_story_count = c.mature_public_story_count + mature_public_stories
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

ALTER TABLE categories
    DROP COLUMN not_rated_story_count,
    DROP COLUMN not_rated_public_story_count;
