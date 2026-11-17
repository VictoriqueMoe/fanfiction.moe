-- +goose Up
CREATE INDEX idx_fanfics_views ON fanfics (view_count DESC, updated_at DESC, id);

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
CREATE OR REPLACE FUNCTION fanfic_categories_refresh_scopes() RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'UPDATE' THEN
        IF NOT EXISTS (SELECT category_id, fanfic_id FROM changed_stories EXCEPT SELECT category_id, fanfic_id FROM moved_from)
           AND NOT EXISTS (SELECT category_id, fanfic_id FROM moved_from EXCEPT SELECT category_id, fanfic_id FROM changed_stories) THEN
            RETURN NULL;
        END IF;
    END IF;

    PERFORM 1 FROM fanfics f
    WHERE f.id IN (SELECT DISTINCT changed_stories.fanfic_id FROM changed_stories)
      AND f.catalogue_scopes IS DISTINCT FROM story_scopes(f.id)
    ORDER BY f.id FOR NO KEY UPDATE;

    UPDATE fanfics f
    SET catalogue_scopes = story_scopes(f.id)
    WHERE f.id IN (SELECT DISTINCT changed_stories.fanfic_id FROM changed_stories)
      AND f.catalogue_scopes IS DISTINCT FROM story_scopes(f.id);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER fanfic_categories_moved_scopes ON fanfic_categories;

CREATE TRIGGER fanfic_categories_moved_scopes
    AFTER UPDATE ON fanfic_categories
    REFERENCING OLD TABLE AS moved_from NEW TABLE AS changed_stories
    FOR EACH STATEMENT EXECUTE FUNCTION fanfic_categories_refresh_scopes();

-- +goose Down
DROP TRIGGER fanfic_categories_moved_scopes ON fanfic_categories;

CREATE TRIGGER fanfic_categories_moved_scopes
    AFTER UPDATE ON fanfic_categories
    REFERENCING NEW TABLE AS changed_stories
    FOR EACH STATEMENT EXECUTE FUNCTION fanfic_categories_refresh_scopes();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_refresh_scopes() RETURNS TRIGGER AS $$
BEGIN
    PERFORM 1 FROM fanfics f
    WHERE f.id IN (SELECT DISTINCT changed_stories.fanfic_id FROM changed_stories)
      AND f.catalogue_scopes IS DISTINCT FROM story_scopes(f.id)
    ORDER BY f.id FOR NO KEY UPDATE;

    UPDATE fanfics f
    SET catalogue_scopes = story_scopes(f.id)
    WHERE f.id IN (SELECT DISTINCT changed_stories.fanfic_id FROM changed_stories)
      AND f.catalogue_scopes IS DISTINCT FROM story_scopes(f.id);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_recount() RETURNS TRIGGER AS $$
BEGIN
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

DROP INDEX idx_fanfics_views;
