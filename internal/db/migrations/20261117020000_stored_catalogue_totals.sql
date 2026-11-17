-- +goose Up
DROP VIEW category_totals;

CREATE TABLE category_totals (
    scope TEXT PRIMARY KEY,
    category_count INTEGER NOT NULL DEFAULT 0,
    public_category_count INTEGER NOT NULL DEFAULT 0,
    story_count BIGINT NOT NULL DEFAULT 0,
    public_story_count BIGINT NOT NULL DEFAULT 0
);

ALTER TABLE fanfics ADD COLUMN catalogue_scopes TEXT[] NOT NULL DEFAULT ARRAY['no-fandom'];

-- +goose StatementBegin
CREATE FUNCTION category_universe_live(universe UUID) RETURNS BOOLEAN AS $$
    SELECT universe IS NULL OR NOT EXISTS (SELECT 1 FROM universes u WHERE u.id = universe AND u.deleted_at IS NOT NULL)
$$ LANGUAGE sql STABLE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION story_scopes(story UUID) RETURNS TEXT[] AS $$
    SELECT CASE
        WHEN NOT EXISTS (SELECT 1 FROM fanfic_categories fc WHERE fc.fanfic_id = story) THEN ARRAY['no-fandom']
        ELSE ARRAY(
            SELECT DISTINCT COALESCE(c.media_type, 'universe')
            FROM fanfic_categories fc
            JOIN categories c ON c.id = fc.category_id
            WHERE fc.fanfic_id = story AND category_universe_live(c.universe_id)
            ORDER BY 1
        )
    END
$$ LANGUAGE sql STABLE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION fanfics_count_in_catalogue() RETURNS TRIGGER AS $$
DECLARE
    old_scopes TEXT[] := '{}';
    new_scopes TEXT[] := '{}';
    was_counted BOOLEAN := false;
    was_public BOOLEAN := false;
    is_counted BOOLEAN := false;
    is_public BOOLEAN := false;
BEGIN
    IF TG_OP <> 'INSERT' THEN
        old_scopes := OLD.catalogue_scopes;
        was_counted := OLD.status <> 'draft' AND OLD.rating IN ('general', 'teen');
        was_public := was_counted AND OLD.visibility = 'public';
    END IF;

    IF TG_OP <> 'DELETE' THEN
        new_scopes := NEW.catalogue_scopes;
        is_counted := NEW.status <> 'draft' AND NEW.rating IN ('general', 'teen');
        is_public := is_counted AND NEW.visibility = 'public';
    END IF;

    INSERT INTO category_totals AS t (scope, story_count, public_story_count)
    SELECT moved.scope, SUM(moved.stories), SUM(moved.public_stories)
    FROM (
        SELECT scope, -1 AS stories, -was_public::int AS public_stories FROM unnest(old_scopes) AS scope WHERE was_counted
        UNION ALL
        SELECT scope, 1, is_public::int FROM unnest(new_scopes) AS scope WHERE is_counted
    ) moved
    GROUP BY moved.scope
    HAVING SUM(moved.stories) <> 0 OR SUM(moved.public_stories) <> 0
    ORDER BY moved.scope
    ON CONFLICT (scope) DO UPDATE
    SET story_count = t.story_count + EXCLUDED.story_count,
        public_story_count = t.public_story_count + EXCLUDED.public_story_count;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION fanfic_categories_refresh_scopes() RETURNS TRIGGER AS $$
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
CREATE FUNCTION categories_count_in_catalogue() RETURNS TRIGGER AS $$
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
CREATE FUNCTION universes_count_in_catalogue() RETURNS TRIGGER AS $$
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

UPDATE fanfics f
SET catalogue_scopes = story_scopes(f.id)
WHERE f.catalogue_scopes IS DISTINCT FROM story_scopes(f.id);

INSERT INTO category_totals (scope, category_count, public_category_count, story_count, public_story_count)
SELECT parts.scope, SUM(parts.categories), SUM(parts.public_categories), SUM(parts.stories), SUM(parts.public_stories)
FROM (
    SELECT COALESCE(c.media_type, 'universe') AS scope,
           (c.merged_into IS NULL AND category_universe_live(c.universe_id)
               AND (c.media_type IS NULL OR c.story_count + c.mature_story_count + c.not_rated_story_count > 0))::int AS categories,
           (c.merged_into IS NULL AND category_universe_live(c.universe_id)
               AND (c.media_type IS NULL OR c.public_story_count + c.mature_public_story_count + c.not_rated_public_story_count > 0))::int AS public_categories,
           0 AS stories,
           0 AS public_stories
    FROM categories c
    UNION ALL
    SELECT unnest(f.catalogue_scopes), 0, 0, 1, (f.visibility = 'public')::int
    FROM fanfics f
    WHERE f.status <> 'draft' AND f.rating IN ('general', 'teen')
) parts
GROUP BY parts.scope;

CREATE TRIGGER fanfics_catalogue_added
    AFTER INSERT ON fanfics
    FOR EACH ROW EXECUTE FUNCTION fanfics_count_in_catalogue();

CREATE TRIGGER fanfics_catalogue_changed
    AFTER UPDATE OF status, rating, visibility, catalogue_scopes ON fanfics
    FOR EACH ROW
    WHEN (OLD.status IS DISTINCT FROM NEW.status OR OLD.rating IS DISTINCT FROM NEW.rating
          OR OLD.visibility IS DISTINCT FROM NEW.visibility OR OLD.catalogue_scopes IS DISTINCT FROM NEW.catalogue_scopes)
    EXECUTE FUNCTION fanfics_count_in_catalogue();

CREATE TRIGGER fanfics_catalogue_removed
    AFTER DELETE ON fanfics
    FOR EACH ROW EXECUTE FUNCTION fanfics_count_in_catalogue();

CREATE TRIGGER fanfic_categories_added_scopes
    AFTER INSERT ON fanfic_categories
    REFERENCING NEW TABLE AS changed_stories
    FOR EACH STATEMENT EXECUTE FUNCTION fanfic_categories_refresh_scopes();

CREATE TRIGGER fanfic_categories_removed_scopes
    AFTER DELETE ON fanfic_categories
    REFERENCING OLD TABLE AS changed_stories
    FOR EACH STATEMENT EXECUTE FUNCTION fanfic_categories_refresh_scopes();

CREATE TRIGGER fanfic_categories_moved_scopes
    AFTER UPDATE ON fanfic_categories
    REFERENCING NEW TABLE AS changed_stories
    FOR EACH STATEMENT EXECUTE FUNCTION fanfic_categories_refresh_scopes();

CREATE TRIGGER categories_catalogue
    AFTER INSERT OR UPDATE OR DELETE ON categories
    FOR EACH ROW EXECUTE FUNCTION categories_count_in_catalogue();

CREATE TRIGGER universes_catalogue
    AFTER UPDATE OF deleted_at ON universes
    FOR EACH ROW
    WHEN ((OLD.deleted_at IS NULL) IS DISTINCT FROM (NEW.deleted_at IS NULL))
    EXECUTE FUNCTION universes_count_in_catalogue();

-- +goose Down
DROP TRIGGER universes_catalogue ON universes;
DROP TRIGGER categories_catalogue ON categories;
DROP TRIGGER fanfic_categories_moved_scopes ON fanfic_categories;
DROP TRIGGER fanfic_categories_removed_scopes ON fanfic_categories;
DROP TRIGGER fanfic_categories_added_scopes ON fanfic_categories;
DROP TRIGGER fanfics_catalogue_removed ON fanfics;
DROP TRIGGER fanfics_catalogue_changed ON fanfics;
DROP TRIGGER fanfics_catalogue_added ON fanfics;

DROP FUNCTION universes_count_in_catalogue();
DROP FUNCTION categories_count_in_catalogue();
DROP FUNCTION fanfic_categories_refresh_scopes();
DROP FUNCTION fanfics_count_in_catalogue();
DROP FUNCTION story_scopes(UUID);
DROP FUNCTION category_universe_live(UUID);

ALTER TABLE fanfics DROP COLUMN catalogue_scopes;

DROP TABLE category_totals;

CREATE VIEW category_totals AS
WITH summed AS (
    SELECT COALESCE(c.media_type, 'universe') AS scope,
           COUNT(*) FILTER (WHERE c.merged_into IS NULL AND (c.media_type IS NULL
               OR c.story_count + c.mature_story_count + c.not_rated_story_count > 0))::int AS categories,
           COUNT(*) FILTER (WHERE c.merged_into IS NULL AND (c.media_type IS NULL
               OR c.public_story_count + c.mature_public_story_count + c.not_rated_public_story_count > 0))::int AS public_categories,
           SUM(c.story_count)::bigint AS stories,
           SUM(c.public_story_count)::bigint AS public_stories
    FROM categories c
    LEFT JOIN universes u ON u.id = c.universe_id
    WHERE u.deleted_at IS NULL
    GROUP BY COALESCE(c.media_type, 'universe')
), crossed AS (
    SELECT COALESCE(first_fandom.media_type, 'universe') AS scope,
           COUNT(*) FILTER (WHERE f.status <> 'draft')::bigint AS stories,
           COUNT(*) FILTER (WHERE f.status <> 'draft' AND f.visibility = 'public')::bigint AS public_stories
    FROM fanfic_categories two
    JOIN fanfic_categories one ON one.fanfic_id = two.fanfic_id AND one.position = 0
    JOIN categories first_fandom ON first_fandom.id = one.category_id
    JOIN categories second_fandom ON second_fandom.id = two.category_id
    JOIN fanfics f ON f.id = two.fanfic_id
    WHERE two.position = 1 AND f.rating IN ('general', 'teen')
      AND COALESCE(first_fandom.media_type, 'universe') = COALESCE(second_fandom.media_type, 'universe')
    GROUP BY COALESCE(first_fandom.media_type, 'universe')
), without_fandom AS (
    SELECT 'no-fandom'::text AS scope, 0 AS categories, 0 AS public_categories,
           COUNT(*) FILTER (WHERE f.status <> 'draft')::bigint AS stories,
           COUNT(*) FILTER (WHERE f.status <> 'draft' AND f.visibility = 'public')::bigint AS public_stories
    FROM fanfics f
    WHERE f.rating IN ('general', 'teen')
      AND NOT EXISTS (SELECT 1 FROM fanfic_categories fc WHERE fc.fanfic_id = f.id)
)
SELECT parts.scope,
       SUM(parts.categories)::int AS category_count,
       SUM(parts.public_categories)::int AS public_category_count,
       SUM(parts.stories)::bigint AS story_count,
       SUM(parts.public_stories)::bigint AS public_story_count
FROM (
    SELECT s.scope, s.categories, s.public_categories,
           s.stories - COALESCE(c.stories, 0) AS stories,
           s.public_stories - COALESCE(c.public_stories, 0) AS public_stories
    FROM summed s
    LEFT JOIN crossed c ON c.scope = s.scope
    UNION ALL
    SELECT w.scope, w.categories, w.public_categories, w.stories, w.public_stories FROM without_fandom w
) parts
GROUP BY parts.scope;
