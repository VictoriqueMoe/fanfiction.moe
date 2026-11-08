-- name: ListMediaTypes :many
SELECT mt.slug, mt.name,
       (SELECT COUNT(*) FROM categories c
        WHERE c.media_type = mt.slug AND c.kind = 'media' AND c.merged_into IS NULL)::bigint AS category_count,
       (SELECT COUNT(DISTINCT fc.fanfic_id) FROM fanfic_categories fc
        JOIN categories c ON c.id = fc.category_id
        JOIN fanfics f ON f.id = fc.fanfic_id
        WHERE c.media_type = mt.slug AND f.status <> 'draft'
          AND (sqlc.arg(signed_in)::boolean OR f.visibility = 'public'))::bigint AS story_count
FROM media_types mt
ORDER BY mt.position;

-- name: CountUniverseCategories :one
SELECT (SELECT COUNT(*) FROM categories c WHERE c.kind = 'universe')::bigint AS category_count,
       (SELECT COUNT(DISTINCT fc.fanfic_id) FROM fanfic_categories fc
        JOIN categories c ON c.id = fc.category_id
        JOIN fanfics f ON f.id = fc.fanfic_id
        WHERE c.kind = 'universe' AND f.status <> 'draft'
          AND (sqlc.arg(signed_in)::boolean OR f.visibility = 'public'))::bigint AS story_count;

-- name: MediaTypeExists :one
SELECT EXISTS(SELECT 1 FROM media_types WHERE slug = $1)::boolean;

-- name: GetMediaType :one
SELECT slug, name FROM media_types WHERE slug = $1;

-- name: CountSitemapCategories :one
SELECT COUNT(*) FROM categories c
WHERE c.merged_into IS NULL
  AND EXISTS (SELECT 1 FROM fanfic_categories fc
              JOIN fanfics f ON f.id = fc.fanfic_id
              WHERE fc.category_id = c.id AND f.status <> 'draft' AND f.visibility = 'public');

-- name: ListSitemapCategories :many
SELECT c.id, c.kind FROM categories c
WHERE c.merged_into IS NULL
  AND EXISTS (SELECT 1 FROM fanfic_categories fc
              JOIN fanfics f ON f.id = fc.fanfic_id
              WHERE fc.category_id = c.id AND f.status <> 'draft' AND f.visibility = 'public')
ORDER BY c.created_at, c.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: ListCategoriesByMediaType :many
SELECT c.id, c.name::text AS name, c.status,
       (SELECT COUNT(*) FROM fanfic_categories fc
        JOIN fanfics f ON f.id = fc.fanfic_id
        WHERE fc.category_id = c.id AND f.status <> 'draft'
          AND (sqlc.arg(signed_in)::boolean OR f.visibility = 'public'))::bigint AS story_count
FROM categories c
WHERE c.kind = 'media' AND c.media_type = sqlc.arg(media_type) AND c.merged_into IS NULL
ORDER BY c.name;

-- name: GetCategory :one
SELECT c.id, c.kind, c.media_type, c.universe_id, c.name::text AS name, c.status, c.merged_into, c.created_at,
       u.owner_id AS universe_owner_id,
       COALESCE(o.username, '')::text AS universe_owner_username,
       COALESCE(u.overview, '')::text AS universe_overview,
       COALESCE(u.tagline, '')::text AS universe_tagline,
       COALESCE(u.is_open, TRUE)::boolean AS universe_is_open,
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
       EXISTS (SELECT 1 FROM external_titles t WHERE t.category_id = c.id)::boolean AS from_external,
       EXISTS (SELECT 1 FROM external_titles t WHERE t.category_id = c.id AND NOT t.linked)::boolean AS external_loading,
       ARRAY(SELECT a.alias::text FROM category_aliases a WHERE a.category_id = c.id ORDER BY a.alias::text)::text[] AS aliases
FROM categories c
LEFT JOIN universes u ON u.id = c.universe_id
LEFT JOIN users o ON o.id = u.owner_id
WHERE c.id = ANY(sqlc.arg(ids)::uuid[]);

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
WHERE u.owner_id = $1
ORDER BY c.name;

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
