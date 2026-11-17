-- +goose Up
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

-- +goose Down
DROP VIEW category_totals;

CREATE TABLE category_totals (
    scope TEXT PRIMARY KEY,
    category_count INTEGER NOT NULL DEFAULT 0 CHECK (category_count >= 0),
    story_count BIGINT NOT NULL DEFAULT 0 CHECK (story_count >= 0),
    public_story_count BIGINT NOT NULL DEFAULT 0 CHECK (public_story_count >= 0),
    public_category_count INTEGER NOT NULL DEFAULT 0 CHECK (public_category_count >= 0)
);
