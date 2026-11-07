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
       EXISTS (SELECT 1 FROM external_titles t WHERE t.category_id = c.id AND NOT t.linked)::boolean AS external_loading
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
       EXISTS (SELECT 1 FROM external_titles t WHERE t.category_id = c.id AND NOT t.linked)::boolean AS external_loading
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
INSERT INTO categories (kind, media_type, name, created_by)
VALUES ('media', sqlc.arg(media_type), sqlc.arg(name), sqlc.arg(created_by))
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
