-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION subscriptions_count_category_followers() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    PERFORM 1 FROM categories c
    WHERE c.id IN (SELECT changed.target_id FROM changed WHERE changed.target_kind IN ('universe', 'fandom'))
    ORDER BY c.id FOR NO KEY UPDATE;

    UPDATE categories c
    SET follower_count = c.follower_count + direction * counted.followers
    FROM (
        SELECT target_id, COUNT(*)::int AS followers
        FROM changed
        WHERE target_kind IN ('universe', 'fandom')
        GROUP BY target_id
    ) counted
    WHERE c.id = counted.target_id;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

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
CREATE OR REPLACE FUNCTION categories_count_in_catalogue() RETURNS TRIGGER AS $$
DECLARE
    old_scope TEXT;
    new_scope TEXT;
    was_counted BOOLEAN := false;
    was_public BOOLEAN := false;
    is_counted BOOLEAN := false;
    is_public BOOLEAN := false;
BEGIN
    IF TG_OP <> 'INSERT' THEN
        old_scope := COALESCE(OLD.media_type, 'universe');
        was_counted := OLD.merged_into IS NULL AND category_universe_live(OLD.universe_id)
            AND (OLD.media_type IS NULL OR OLD.story_count + OLD.mature_story_count + OLD.not_rated_story_count > 0);
        was_public := OLD.merged_into IS NULL AND category_universe_live(OLD.universe_id)
            AND (OLD.media_type IS NULL OR OLD.public_story_count + OLD.mature_public_story_count + OLD.not_rated_public_story_count > 0);
    END IF;

    IF TG_OP <> 'DELETE' THEN
        new_scope := COALESCE(NEW.media_type, 'universe');
        is_counted := NEW.merged_into IS NULL AND category_universe_live(NEW.universe_id)
            AND (NEW.media_type IS NULL OR NEW.story_count + NEW.mature_story_count + NEW.not_rated_story_count > 0);
        is_public := NEW.merged_into IS NULL AND category_universe_live(NEW.universe_id)
            AND (NEW.media_type IS NULL OR NEW.public_story_count + NEW.mature_public_story_count + NEW.not_rated_public_story_count > 0);
    END IF;

    IF was_counted IS DISTINCT FROM is_counted OR was_public IS DISTINCT FROM is_public OR old_scope IS DISTINCT FROM new_scope THEN
        INSERT INTO category_totals AS t (scope, category_count, public_category_count)
        SELECT moved.scope, SUM(moved.categories), SUM(moved.public_categories)
        FROM (VALUES (old_scope, -was_counted::int, -was_public::int), (new_scope, is_counted::int, is_public::int))
            AS moved (scope, categories, public_categories)
        WHERE moved.scope IS NOT NULL
        GROUP BY moved.scope
        HAVING SUM(moved.categories) <> 0 OR SUM(moved.public_categories) <> 0
        ORDER BY moved.scope
        ON CONFLICT (scope) DO UPDATE
        SET category_count = t.category_count + EXCLUDED.category_count,
            public_category_count = t.public_category_count + EXCLUDED.public_category_count;
    END IF;

    IF TG_OP = 'UPDATE' AND OLD.media_type IS DISTINCT FROM NEW.media_type THEN
        PERFORM 1 FROM fanfics f
        WHERE f.id IN (SELECT fc.fanfic_id FROM fanfic_categories fc WHERE fc.category_id = NEW.id)
          AND f.catalogue_scopes IS DISTINCT FROM story_scopes(f.id)
        ORDER BY f.id FOR NO KEY UPDATE;

        UPDATE fanfics f
        SET catalogue_scopes = story_scopes(f.id)
        FROM fanfic_categories fc
        WHERE fc.category_id = NEW.id AND f.id = fc.fanfic_id
          AND f.catalogue_scopes IS DISTINCT FROM story_scopes(f.id);
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION universes_count_in_catalogue() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := CASE WHEN NEW.deleted_at IS NULL THEN 1 ELSE -1 END;
BEGIN
    INSERT INTO category_totals AS t (scope, category_count, public_category_count)
    SELECT COALESCE(c.media_type, 'universe'),
           direction * COUNT(*) FILTER (WHERE c.media_type IS NULL OR c.story_count + c.mature_story_count + c.not_rated_story_count > 0),
           direction * COUNT(*) FILTER (WHERE c.media_type IS NULL OR c.public_story_count + c.mature_public_story_count + c.not_rated_public_story_count > 0)
    FROM categories c
    WHERE c.universe_id = NEW.id AND c.merged_into IS NULL
    GROUP BY COALESCE(c.media_type, 'universe')
    ORDER BY COALESCE(c.media_type, 'universe')
    ON CONFLICT (scope) DO UPDATE
    SET category_count = t.category_count + EXCLUDED.category_count,
        public_category_count = t.public_category_count + EXCLUDED.public_category_count;

    PERFORM 1 FROM fanfics f
    WHERE f.id IN (SELECT fc.fanfic_id FROM fanfic_categories fc JOIN categories c ON c.id = fc.category_id WHERE c.universe_id = NEW.id)
      AND f.catalogue_scopes IS DISTINCT FROM story_scopes(f.id)
    ORDER BY f.id FOR NO KEY UPDATE;

    UPDATE fanfics f
    SET catalogue_scopes = story_scopes(f.id)
    FROM fanfic_categories fc
    JOIN categories c ON c.id = fc.category_id
    WHERE c.universe_id = NEW.id AND f.id = fc.fanfic_id
      AND f.catalogue_scopes IS DISTINCT FROM story_scopes(f.id);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION subscriptions_count_category_followers() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    UPDATE categories c
    SET follower_count = c.follower_count + direction * counted.followers
    FROM (
        SELECT target_id, COUNT(*)::int AS followers
        FROM changed
        WHERE target_kind IN ('universe', 'fandom')
        GROUP BY target_id
    ) counted
    WHERE c.id = counted.target_id;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_refresh_scopes() RETURNS TRIGGER AS $$
BEGIN
    UPDATE fanfics f
    SET catalogue_scopes = story_scopes(f.id)
    WHERE f.id IN (SELECT DISTINCT changed_stories.fanfic_id FROM changed_stories)
      AND f.catalogue_scopes IS DISTINCT FROM story_scopes(f.id);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION categories_count_in_catalogue() RETURNS TRIGGER AS $$
DECLARE
    old_scope TEXT;
    new_scope TEXT;
    was_counted BOOLEAN := false;
    was_public BOOLEAN := false;
    is_counted BOOLEAN := false;
    is_public BOOLEAN := false;
BEGIN
    IF TG_OP <> 'INSERT' THEN
        old_scope := COALESCE(OLD.media_type, 'universe');
        was_counted := OLD.merged_into IS NULL AND category_universe_live(OLD.universe_id)
            AND (OLD.media_type IS NULL OR OLD.story_count + OLD.mature_story_count + OLD.not_rated_story_count > 0);
        was_public := OLD.merged_into IS NULL AND category_universe_live(OLD.universe_id)
            AND (OLD.media_type IS NULL OR OLD.public_story_count + OLD.mature_public_story_count + OLD.not_rated_public_story_count > 0);
    END IF;

    IF TG_OP <> 'DELETE' THEN
        new_scope := COALESCE(NEW.media_type, 'universe');
        is_counted := NEW.merged_into IS NULL AND category_universe_live(NEW.universe_id)
            AND (NEW.media_type IS NULL OR NEW.story_count + NEW.mature_story_count + NEW.not_rated_story_count > 0);
        is_public := NEW.merged_into IS NULL AND category_universe_live(NEW.universe_id)
            AND (NEW.media_type IS NULL OR NEW.public_story_count + NEW.mature_public_story_count + NEW.not_rated_public_story_count > 0);
    END IF;

    IF was_counted IS DISTINCT FROM is_counted OR was_public IS DISTINCT FROM is_public OR old_scope IS DISTINCT FROM new_scope THEN
        INSERT INTO category_totals AS t (scope, category_count, public_category_count)
        SELECT moved.scope, SUM(moved.categories), SUM(moved.public_categories)
        FROM (VALUES (old_scope, -was_counted::int, -was_public::int), (new_scope, is_counted::int, is_public::int))
            AS moved (scope, categories, public_categories)
        WHERE moved.scope IS NOT NULL
        GROUP BY moved.scope
        HAVING SUM(moved.categories) <> 0 OR SUM(moved.public_categories) <> 0
        ORDER BY moved.scope
        ON CONFLICT (scope) DO UPDATE
        SET category_count = t.category_count + EXCLUDED.category_count,
            public_category_count = t.public_category_count + EXCLUDED.public_category_count;
    END IF;

    IF TG_OP = 'UPDATE' AND OLD.media_type IS DISTINCT FROM NEW.media_type THEN
        UPDATE fanfics f
        SET catalogue_scopes = story_scopes(f.id)
        FROM fanfic_categories fc
        WHERE fc.category_id = NEW.id AND f.id = fc.fanfic_id
          AND f.catalogue_scopes IS DISTINCT FROM story_scopes(f.id);
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION universes_count_in_catalogue() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := CASE WHEN NEW.deleted_at IS NULL THEN 1 ELSE -1 END;
BEGIN
    INSERT INTO category_totals AS t (scope, category_count, public_category_count)
    SELECT COALESCE(c.media_type, 'universe'),
           direction * COUNT(*) FILTER (WHERE c.media_type IS NULL OR c.story_count + c.mature_story_count + c.not_rated_story_count > 0),
           direction * COUNT(*) FILTER (WHERE c.media_type IS NULL OR c.public_story_count + c.mature_public_story_count + c.not_rated_public_story_count > 0)
    FROM categories c
    WHERE c.universe_id = NEW.id AND c.merged_into IS NULL
    GROUP BY COALESCE(c.media_type, 'universe')
    ORDER BY COALESCE(c.media_type, 'universe')
    ON CONFLICT (scope) DO UPDATE
    SET category_count = t.category_count + EXCLUDED.category_count,
        public_category_count = t.public_category_count + EXCLUDED.public_category_count;

    UPDATE fanfics f
    SET catalogue_scopes = story_scopes(f.id)
    FROM fanfic_categories fc
    JOIN categories c ON c.id = fc.category_id
    WHERE c.universe_id = NEW.id AND f.id = fc.fanfic_id
      AND f.catalogue_scopes IS DISTINCT FROM story_scopes(f.id);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
