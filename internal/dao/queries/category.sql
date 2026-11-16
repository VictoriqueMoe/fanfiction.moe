-- name: ListMediaTypes :many
SELECT mt.slug, mt.name,
       (CASE WHEN sqlc.arg(signed_in)::boolean THEN COALESCE(t.category_count, 0) ELSE COALESCE(t.public_category_count, 0) END)::bigint AS category_count,
       (CASE WHEN sqlc.arg(signed_in)::boolean THEN COALESCE(t.story_count, 0) ELSE COALESCE(t.public_story_count, 0) END)::bigint AS story_count
FROM media_types mt
LEFT JOIN category_totals t ON t.scope = mt.slug
ORDER BY mt.position;

-- name: CountUniverseCategories :one
SELECT COALESCE(SUM(CASE WHEN sqlc.arg(signed_in)::boolean THEN t.category_count ELSE t.public_category_count END), 0)::bigint AS category_count,
       COALESCE(SUM(CASE WHEN sqlc.arg(signed_in)::boolean THEN t.story_count ELSE t.public_story_count END), 0)::bigint AS story_count
FROM category_totals t
WHERE t.scope = 'universe';

-- name: CountStoriesWithoutFandom :one
SELECT COALESCE(SUM(CASE WHEN sqlc.arg(signed_in)::boolean THEN t.story_count ELSE t.public_story_count END), 0)::bigint AS story_count
FROM category_totals t
WHERE t.scope = 'no-fandom';

-- name: RefreshCategoryTotals :execrows
WITH summed AS (
    SELECT COALESCE(c.media_type, 'universe') AS scope,
           COUNT(*) FILTER (WHERE c.merged_into IS NULL AND (c.media_type IS NULL OR c.story_count + c.mature_story_count > 0))::int AS categories,
           COUNT(*) FILTER (WHERE c.merged_into IS NULL AND (c.media_type IS NULL OR c.public_story_count + c.mature_public_story_count > 0))::int AS public_categories,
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
), fresh AS (
    SELECT parts.scope, SUM(parts.categories)::int AS categories, SUM(parts.public_categories)::int AS public_categories,
           SUM(parts.stories)::bigint AS stories, SUM(parts.public_stories)::bigint AS public_stories
    FROM (
        SELECT s.scope, s.categories, s.public_categories,
               s.stories - COALESCE(c.stories, 0) AS stories,
               s.public_stories - COALESCE(c.public_stories, 0) AS public_stories
        FROM summed s
        LEFT JOIN crossed c ON c.scope = s.scope
        UNION ALL
        SELECT w.scope, w.categories, w.public_categories, w.stories, w.public_stories FROM without_fandom w
    ) parts
    GROUP BY parts.scope
), gone AS (
    DELETE FROM category_totals t WHERE NOT EXISTS (SELECT 1 FROM fresh WHERE fresh.scope = t.scope)
)
INSERT INTO category_totals (scope, category_count, public_category_count, story_count, public_story_count)
SELECT fresh.scope, fresh.categories, fresh.public_categories, fresh.stories, fresh.public_stories FROM fresh
ON CONFLICT (scope) DO UPDATE
SET category_count = EXCLUDED.category_count,
    public_category_count = EXCLUDED.public_category_count,
    story_count = EXCLUDED.story_count,
    public_story_count = EXCLUDED.public_story_count;

-- name: MediaTypeExists :one
SELECT EXISTS(SELECT 1 FROM media_types WHERE slug = $1)::boolean;

-- name: GetMediaType :one
SELECT slug, name FROM media_types WHERE slug = $1;

-- name: GetMediaTypeTotals :one
SELECT mt.slug, mt.name,
       (CASE WHEN sqlc.arg(signed_in)::boolean THEN COALESCE(t.category_count, 0) ELSE COALESCE(t.public_category_count, 0) END)::bigint AS category_count,
       (CASE WHEN sqlc.arg(signed_in)::boolean THEN COALESCE(t.story_count, 0) ELSE COALESCE(t.public_story_count, 0) END)::bigint AS story_count
FROM media_types mt
LEFT JOIN category_totals t ON t.scope = mt.slug
WHERE mt.slug = sqlc.arg(slug);

-- name: CountSitemapCategories :one
SELECT COUNT(*) FROM categories c
WHERE c.merged_into IS NULL
  AND NOT EXISTS (SELECT 1 FROM universes u WHERE u.id = c.universe_id AND u.deleted_at IS NOT NULL)
  AND EXISTS (SELECT 1 FROM fanfic_categories fc
              JOIN fanfics f ON f.id = fc.fanfic_id
              WHERE fc.category_id = c.id AND f.status <> 'draft' AND f.visibility = 'public');

-- name: ListSitemapCategories :many
SELECT c.id, c.kind FROM categories c
WHERE c.merged_into IS NULL
  AND NOT EXISTS (SELECT 1 FROM universes u WHERE u.id = c.universe_id AND u.deleted_at IS NOT NULL)
  AND EXISTS (SELECT 1 FROM fanfic_categories fc
              JOIN fanfics f ON f.id = fc.fanfic_id
              WHERE fc.category_id = c.id AND f.status <> 'draft' AND f.visibility = 'public')
ORDER BY c.created_at, c.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountCategoriesByMediaType :one
SELECT COUNT(*) FROM categories c
WHERE c.kind = 'media' AND c.media_type = sqlc.arg(media_type) AND c.merged_into IS NULL
  AND (CASE WHEN sqlc.arg(signed_in)::boolean THEN c.story_count + c.mature_story_count ELSE c.public_story_count + c.mature_public_story_count END) > 0
  AND (sqlc.arg(letter)::text = '' OR c.first_letter = sqlc.arg(letter)::text);

-- name: CountSearchedCategoriesByMediaType :one
WITH matched AS (
    SELECT n.id FROM categories n
    WHERE n.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR n.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text)
       OR sqlc.arg(search)::text <% n.name::text
    UNION
    SELECT a.category_id FROM category_aliases a
    WHERE a.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR a.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text)
       OR sqlc.arg(search)::text <% a.alias::text
)
SELECT COUNT(*)
FROM matched m
JOIN categories c ON c.id = m.id
WHERE c.kind = 'media' AND c.media_type = sqlc.arg(media_type) AND c.merged_into IS NULL
  AND (CASE WHEN sqlc.arg(signed_in)::boolean THEN c.story_count + c.mature_story_count ELSE c.public_story_count + c.mature_public_story_count END) > 0
  AND (sqlc.arg(letter)::text = '' OR c.first_letter = sqlc.arg(letter)::text);

-- name: GetCategory :one
SELECT c.id, c.kind, c.media_type, c.universe_id, c.name::text AS name, c.status, c.merged_into, c.created_at,
       u.owner_id AS universe_owner_id,
       COALESCE(o.username, '')::text AS universe_owner_username,
       COALESCE(u.overview, '')::text AS universe_overview,
       COALESCE(u.tagline, '')::text AS universe_tagline,
       COALESCE(u.is_open, TRUE)::boolean AS universe_is_open,
       (u.deleted_at IS NOT NULL)::boolean AS universe_deleted,
       EXISTS (SELECT 1 FROM external_titles t WHERE t.category_id = c.id)::boolean AS from_external,
       EXISTS (SELECT 1 FROM external_titles t WHERE t.category_id = c.id AND NOT t.linked)::boolean AS external_loading,
       ARRAY(SELECT a.alias::text FROM category_aliases a WHERE a.category_id = c.id ORDER BY a.alias::text)::text[] AS aliases
FROM categories c
LEFT JOIN universes u ON u.id = c.universe_id
LEFT JOIN users o ON o.id = u.owner_id
WHERE c.id = $1;

-- name: ListCategoriesByIDs :many
SELECT c.id, c.kind, c.media_type, c.universe_id, c.name::text AS name, c.status, c.merged_into, c.created_at,
       u.owner_id AS universe_owner_id,
       COALESCE(o.username, '')::text AS universe_owner_username,
       COALESCE(u.overview, '')::text AS universe_overview,
       COALESCE(u.tagline, '')::text AS universe_tagline,
       COALESCE(u.is_open, TRUE)::boolean AS universe_is_open,
       (u.deleted_at IS NOT NULL)::boolean AS universe_deleted,
       EXISTS (SELECT 1 FROM external_titles t WHERE t.category_id = c.id)::boolean AS from_external,
       EXISTS (SELECT 1 FROM external_titles t WHERE t.category_id = c.id AND NOT t.linked)::boolean AS external_loading,
       ARRAY(SELECT a.alias::text FROM category_aliases a WHERE a.category_id = c.id ORDER BY a.alias::text)::text[] AS aliases
FROM categories c
LEFT JOIN universes u ON u.id = c.universe_id
LEFT JOIN users o ON o.id = u.owner_id
WHERE c.id = ANY(sqlc.arg(ids)::uuid[]);

-- name: ListCategoriesWrittenBy :many
SELECT c.id, c.kind, c.media_type, c.universe_id, c.name::text AS name, c.status, c.merged_into, c.created_at,
       u.owner_id AS universe_owner_id,
       COALESCE(o.username, '')::text AS universe_owner_username,
       COALESCE(u.overview, '')::text AS universe_overview,
       COALESCE(u.tagline, '')::text AS universe_tagline,
       COALESCE(u.is_open, TRUE)::boolean AS universe_is_open,
       (u.deleted_at IS NOT NULL)::boolean AS universe_deleted,
       EXISTS (SELECT 1 FROM external_titles t WHERE t.category_id = c.id)::boolean AS from_external,
       EXISTS (SELECT 1 FROM external_titles t WHERE t.category_id = c.id AND NOT t.linked)::boolean AS external_loading,
       ARRAY(SELECT a.alias::text FROM category_aliases a WHERE a.category_id = c.id ORDER BY a.alias::text)::text[] AS aliases
FROM categories c
JOIN (
    SELECT fc.category_id, MAX(f.updated_at) AS last_written
    FROM fanfic_categories fc
    JOIN fanfics f ON f.id = fc.fanfic_id
    WHERE f.user_id = sqlc.arg(user_id)
    GROUP BY fc.category_id
) written ON written.category_id = c.id
LEFT JOIN universes u ON u.id = c.universe_id
LEFT JOIN users o ON o.id = u.owner_id
WHERE c.merged_into IS NULL AND u.deleted_at IS NULL
ORDER BY written.last_written DESC, c.id
LIMIT sqlc.arg(row_limit);

-- name: ListCategoryAliases :many
SELECT category_id, alias::text AS alias FROM category_aliases
WHERE category_id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY alias;

-- name: MediaCategoryNameTaken :one
SELECT EXISTS (
    SELECT 1 FROM categories c
    WHERE c.kind = 'media' AND c.media_type = sqlc.arg(media_type)::text AND c.merged_into IS NULL
      AND (c.name = sqlc.arg(name)::citext
           OR EXISTS (SELECT 1 FROM category_aliases a WHERE a.category_id = c.id AND a.alias = sqlc.arg(name)::citext))
)::boolean AS taken;

-- name: CreateMediaCategory :one
INSERT INTO categories (kind, media_type, name, created_by, different_work)
VALUES ('media', sqlc.arg(media_type), sqlc.arg(name), sqlc.arg(created_by), sqlc.arg(different_work))
RETURNING id;

-- name: CreateUniverse :one
INSERT INTO universes (owner_id, overview) VALUES ($1, $2) RETURNING id;

-- name: CreateUniverseCategory :one
INSERT INTO categories (kind, universe_id, name, status, created_by)
VALUES ('universe', sqlc.arg(universe_id), sqlc.arg(name), 'reviewed', sqlc.arg(created_by))
RETURNING id;

-- name: ListUniverseCategoriesByOwner :many
SELECT c.id, c.name::text AS name
FROM categories c
JOIN universes u ON u.id = c.universe_id
WHERE u.owner_id = sqlc.arg(owner_id) AND (sqlc.arg(include_deleted)::boolean OR u.deleted_at IS NULL)
ORDER BY c.name;

-- name: DeleteUniverseCategoriesOfOwner :exec
DELETE FROM categories WHERE universe_id IN (SELECT id FROM universes WHERE owner_id = $1);

-- name: MarkUniverseDeleted :exec
UPDATE universes SET deleted_at = NOW(), overview = '', tagline = '', is_open = FALSE, updated_at = NOW()
WHERE id = $1;

-- name: FindMediaCategoryByName :one
SELECT c.id
FROM categories c
WHERE c.kind = 'media' AND c.merged_into IS NULL
  AND (sqlc.arg(media_type)::text = '' OR c.media_type = sqlc.arg(media_type)::text)
  AND (c.name = sqlc.arg(name)::citext
       OR EXISTS (SELECT 1 FROM category_aliases a WHERE a.category_id = c.id AND a.alias = sqlc.arg(name)::citext))
ORDER BY (c.status = 'reviewed') DESC, c.created_at
LIMIT 1;

-- name: FindListedFandom :one
SELECT c.id, bool_or(t.category_id IS NOT NULL)::boolean AS from_external
FROM categories c
LEFT JOIN external_titles t ON t.category_id = c.id
WHERE c.kind = 'media' AND c.merged_into IS NULL
  AND c.media_type = sqlc.arg(media_type)::text AND c.name = sqlc.arg(name)::citext
GROUP BY c.id;

-- name: ListHandAddedFandoms :many
SELECT c.id
FROM categories c
WHERE c.kind = 'media' AND c.merged_into IS NULL AND NOT c.different_work
  AND NOT EXISTS (SELECT 1 FROM external_titles t WHERE t.category_id = c.id)
  AND (c.name = ANY(sqlc.arg(names)::text[]::citext[])
       OR EXISTS (SELECT 1 FROM category_aliases a WHERE a.category_id = c.id AND a.alias = ANY(sqlc.arg(names)::text[]::citext[])));

-- name: ListFoldableFandoms :many
WITH names AS (
    SELECT c.id, c.name AS label FROM categories c WHERE c.kind = 'media' AND c.merged_into IS NULL
    UNION
    SELECT c.id, a.alias FROM category_aliases a JOIN categories c ON c.id = a.category_id
    WHERE c.kind = 'media' AND c.merged_into IS NULL
),
listed AS (
    SELECT DISTINCT category_id AS id FROM external_titles WHERE category_id IS NOT NULL
)
SELECT DISTINCT ON (added.id) added.id AS source_id, target_name.id AS target_id
FROM categories added
JOIN names added_name ON added_name.id = added.id
JOIN names target_name ON target_name.label = added_name.label AND target_name.id <> added.id
JOIN listed target ON target.id = target_name.id
WHERE added.kind = 'media' AND added.merged_into IS NULL AND NOT added.different_work
  AND NOT EXISTS (SELECT 1 FROM listed own WHERE own.id = added.id)
ORDER BY added.id, target_name.id;

-- name: InsertListedFandom :one
INSERT INTO categories (kind, media_type, name, status)
VALUES ('media', sqlc.arg(media_type)::text, sqlc.arg(name)::text, 'reviewed')
RETURNING id;

-- name: AddListedFandomAliases :exec
INSERT INTO category_aliases (category_id, alias)
SELECT sqlc.arg(category_id)::uuid, alias
FROM unnest(sqlc.arg(aliases)::text[]) AS alias
LEFT JOIN categories c ON c.id = sqlc.arg(category_id)::uuid AND c.name = alias::citext
WHERE alias <> '' AND c.id IS NULL
ON CONFLICT DO NOTHING;

-- name: MoveListedFandomAliases :exec
WITH moved AS (
    DELETE FROM category_aliases
    WHERE category_id = sqlc.arg(source_id)::uuid AND alias = ANY(sqlc.arg(aliases)::text[]::citext[])
    RETURNING alias
)
INSERT INTO category_aliases (category_id, alias)
SELECT c.id, moved.alias
FROM moved
JOIN categories c ON c.id = sqlc.arg(target_id)::uuid
WHERE c.name <> moved.alias
ON CONFLICT DO NOTHING;

-- name: UpdateUniverseDetails :execrows
UPDATE universes u SET tagline = sqlc.arg(tagline), overview = sqlc.arg(overview), is_open = sqlc.arg(is_open), updated_at = NOW()
FROM categories c
WHERE c.id = sqlc.arg(category_id) AND c.universe_id = u.id;

-- name: RenameUniverseCategory :exec
UPDATE categories SET name = sqlc.arg(name) WHERE id = sqlc.arg(category_id) AND kind = 'universe';

-- name: ListUniverses :many
SELECT c.id, c.name::text AS name, u.tagline, u.owner_id,
       o.username AS owner_username, o.display_name AS owner_display_name,
       (SELECT COUNT(*) FROM fanfic_categories fc
        JOIN fanfics f ON f.id = fc.fanfic_id
        WHERE fc.category_id = c.id AND f.status <> 'draft'
          AND (sqlc.arg(signed_in)::boolean OR f.visibility = 'public'))::int AS story_count,
       (SELECT COUNT(*) FROM characters ch WHERE ch.category_id = c.id AND ch.merged_into IS NULL)::int AS character_count,
       COUNT(*) OVER ()::int AS total
FROM categories c
JOIN universes u ON u.id = c.universe_id
JOIN users o ON o.id = u.owner_id
WHERE c.kind = 'universe'
  AND u.deleted_at IS NULL
  AND (sqlc.narg(owner_id)::uuid IS NULL OR u.owner_id = sqlc.narg(owner_id)::uuid)
  AND (sqlc.arg(search)::text = ''
       OR c.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR c.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text))
ORDER BY u.updated_at DESC, c.name
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: AddCategoryAlias :exec
INSERT INTO category_aliases (category_id, alias) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: MoveCategoryAliases :exec
INSERT INTO category_aliases (category_id, alias)
SELECT sqlc.arg(target_id), a.alias FROM category_aliases a WHERE a.category_id = sqlc.arg(source_id)
ON CONFLICT DO NOTHING;

-- name: ListCategoriesMergedInto :many
SELECT id FROM categories WHERE merged_into = $1;

-- name: MarkCategoryMerged :exec
UPDATE categories SET merged_into = sqlc.arg(target_id)
WHERE id = sqlc.arg(source_id) OR merged_into = sqlc.arg(source_id);

-- name: CountUnreviewedMediaCategories :one
SELECT COUNT(*) FROM categories c
WHERE c.kind = 'media' AND c.status = 'unreviewed' AND c.merged_into IS NULL
  AND (sqlc.arg(search)::text = ''
       OR c.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR c.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text));

-- name: ListUnreviewedMediaCategories :many
SELECT c.id, c.name::text AS name, COALESCE(c.media_type, '')::text AS media_type, c.created_at,
       COALESCE(u.username, '')::text AS created_by_username,
       COUNT(fc.fanfic_id)::bigint AS story_count
FROM categories c
LEFT JOIN users u ON u.id = c.created_by
LEFT JOIN fanfic_categories fc ON fc.category_id = c.id
WHERE c.kind = 'media' AND c.status = 'unreviewed' AND c.merged_into IS NULL
  AND (sqlc.arg(search)::text = ''
       OR c.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR c.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text))
GROUP BY c.id, u.username
ORDER BY c.created_at, c.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: ListSimilarMediaCategories :many
SELECT src.id AS source_id, s.id, s.name::text AS name, COALESCE(s.media_type, '')::text AS media_type
FROM categories src
CROSS JOIN LATERAL (
    SELECT o.id, o.name, o.media_type
    FROM categories o
    WHERE o.kind = 'media' AND o.merged_into IS NULL AND o.id <> src.id AND o.name::text % src.name::text
    ORDER BY similarity(o.name::text, src.name::text) DESC, o.name
    LIMIT 3
) s
WHERE src.id = ANY(sqlc.arg(ids)::uuid[]);

-- name: ApproveMediaCategory :execrows
UPDATE categories SET status = 'reviewed'
WHERE id = $1 AND kind = 'media' AND merged_into IS NULL;

-- name: RenameMediaCategory :execrows
UPDATE categories SET name = sqlc.arg(name)
WHERE id = sqlc.arg(id) AND kind = 'media' AND merged_into IS NULL;

-- name: SetCategoryMediaType :execrows
UPDATE categories SET media_type = sqlc.arg(media_type)
WHERE id = sqlc.arg(id) AND kind = 'media' AND merged_into IS NULL;

-- name: DeleteCategory :exec
DELETE FROM categories WHERE id = $1;
