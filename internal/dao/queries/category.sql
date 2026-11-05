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

-- name: ListSitemapCategories :many
SELECT c.id, c.kind FROM categories c
WHERE c.merged_into IS NULL
  AND EXISTS (SELECT 1 FROM fanfic_categories fc
              JOIN fanfics f ON f.id = fc.fanfic_id
              WHERE fc.category_id = c.id AND f.status <> 'draft' AND f.visibility = 'public')
ORDER BY c.created_at
LIMIT sqlc.arg(row_limit);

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
       COALESCE(u.is_open, TRUE)::boolean AS universe_is_open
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
       COALESCE(u.is_open, TRUE)::boolean AS universe_is_open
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

-- name: AddCategoryAlias :exec
INSERT INTO category_aliases (category_id, alias) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: RepointFanficCategories :exec
UPDATE fanfic_categories fc SET category_id = sqlc.arg(target_id)
WHERE fc.category_id = sqlc.arg(source_id)
  AND NOT EXISTS (SELECT 1 FROM fanfic_categories x WHERE x.fanfic_id = fc.fanfic_id AND x.category_id = sqlc.arg(target_id));

-- name: DeleteFanficCategoriesFor :exec
DELETE FROM fanfic_categories WHERE category_id = $1;

-- name: MoveCategoryAliases :exec
INSERT INTO category_aliases (category_id, alias)
SELECT sqlc.arg(target_id), a.alias FROM category_aliases a WHERE a.category_id = sqlc.arg(source_id)
ON CONFLICT DO NOTHING;

-- name: MarkCategoryMerged :exec
UPDATE categories SET merged_into = sqlc.arg(target_id)
WHERE id = sqlc.arg(source_id) OR merged_into = sqlc.arg(source_id);

-- name: ListCharacterNameClashes :many
SELECT s.id AS source_id, t.id AS target_id
FROM characters s
JOIN characters t ON t.category_id = sqlc.arg(target_category_id) AND t.name = s.name AND t.merged_into IS NULL AND NOT t.is_original
WHERE s.category_id = sqlc.arg(source_category_id) AND s.merged_into IS NULL AND NOT s.is_original;

-- name: MoveCharactersToCategory :exec
UPDATE characters ch SET category_id = sqlc.arg(target_category_id)
WHERE ch.category_id = sqlc.arg(source_category_id)
  AND (ch.is_original OR ch.merged_into IS NOT NULL OR NOT EXISTS (
      SELECT 1 FROM characters t
      WHERE t.category_id = sqlc.arg(target_category_id) AND t.name = ch.name AND t.merged_into IS NULL AND NOT t.is_original
  ));

-- name: ListCharactersByCategory :many
SELECT ch.id, ch.category_id, ch.name::text AS name, ch.is_original, ch.owner_id, ch.status,
       COALESCE(o.username, '')::text AS owner_username,
       ch.description, ch.image_url, ch.image_thumbnail_url, ch.is_open
FROM characters ch
LEFT JOIN users o ON o.id = ch.owner_id
WHERE ch.category_id = ANY(sqlc.arg(category_ids)::uuid[]) AND ch.merged_into IS NULL
ORDER BY ch.name;

-- name: ListCharacterAliases :many
SELECT character_id, alias::text AS alias FROM character_aliases
WHERE character_id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY alias;

-- name: GetCharacter :one
SELECT ch.id, ch.category_id, ch.name::text AS name, ch.is_original, ch.owner_id, ch.status, ch.merged_into,
       COALESCE(o.username, '')::text AS owner_username,
       ch.description, ch.image_url, ch.image_thumbnail_url, ch.is_open
FROM characters ch
LEFT JOIN users o ON o.id = ch.owner_id
WHERE ch.id = $1;

-- name: ListCharactersByIDs :many
SELECT ch.id, ch.category_id, ch.name::text AS name, ch.is_original, ch.owner_id, ch.status, ch.merged_into,
       COALESCE(o.username, '')::text AS owner_username,
       ch.description, ch.image_url, ch.image_thumbnail_url, ch.is_open
FROM characters ch
LEFT JOIN users o ON o.id = ch.owner_id
WHERE ch.id = ANY(sqlc.arg(ids)::uuid[]);

-- name: CharacterNameTaken :one
SELECT EXISTS (
    SELECT 1 FROM characters ch
    WHERE ch.category_id = sqlc.arg(category_id) AND ch.merged_into IS NULL
      AND (ch.name = sqlc.arg(name)::citext
           OR EXISTS (SELECT 1 FROM character_aliases a WHERE a.character_id = ch.id AND a.alias = sqlc.arg(name)::citext))
)::boolean AS taken;

-- name: CreateCharacter :one
INSERT INTO characters (category_id, name, is_original, owner_id, status, created_by)
VALUES (sqlc.arg(category_id), sqlc.arg(name), sqlc.arg(is_original), sqlc.narg(owner_id), sqlc.arg(status), sqlc.arg(created_by))
RETURNING id;

-- name: AddCharacterAlias :exec
INSERT INTO character_aliases (character_id, alias) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: RepointFanficCharacters :exec
UPDATE fanfic_characters fc SET character_id = sqlc.arg(target_id)
WHERE fc.character_id = sqlc.arg(source_id)
  AND NOT EXISTS (SELECT 1 FROM fanfic_characters x WHERE x.fanfic_id = fc.fanfic_id AND x.character_id = sqlc.arg(target_id));

-- name: DeleteFanficCharactersFor :exec
DELETE FROM fanfic_characters WHERE character_id = $1;

-- name: MoveCharacterAliases :exec
INSERT INTO character_aliases (character_id, alias)
SELECT sqlc.arg(target_id), a.alias FROM character_aliases a WHERE a.character_id = sqlc.arg(source_id)
ON CONFLICT DO NOTHING;

-- name: MarkCharacterMerged :exec
UPDATE characters SET merged_into = sqlc.arg(target_id)
WHERE id = sqlc.arg(source_id) OR merged_into = sqlc.arg(source_id);

-- name: CountUnreviewedMediaCategories :one
SELECT COUNT(*) FROM categories c
WHERE c.kind = 'media' AND c.status = 'unreviewed' AND c.merged_into IS NULL;

-- name: ListUnreviewedMediaCategories :many
SELECT c.id, c.name::text AS name, COALESCE(c.media_type, '')::text AS media_type, c.created_at,
       COALESCE(u.username, '')::text AS created_by_username,
       (SELECT COUNT(*) FROM fanfic_categories fc WHERE fc.category_id = c.id)::bigint AS story_count
FROM categories c
LEFT JOIN users u ON u.id = c.created_by
WHERE c.kind = 'media' AND c.status = 'unreviewed' AND c.merged_into IS NULL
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

-- name: CountUnreviewedCharacters :one
SELECT COUNT(*) FROM characters ch
JOIN categories c ON c.id = ch.category_id
WHERE ch.status = 'unreviewed' AND ch.merged_into IS NULL AND NOT ch.is_original AND c.kind = 'media';

-- name: ListUnreviewedCharacters :many
SELECT ch.id, ch.name::text AS name, ch.category_id, c.name::text AS category_name, ch.created_at,
       COALESCE(u.username, '')::text AS created_by_username,
       (SELECT COUNT(*) FROM fanfic_characters fc WHERE fc.character_id = ch.id)::bigint AS story_count
FROM characters ch
JOIN categories c ON c.id = ch.category_id
LEFT JOIN users u ON u.id = ch.created_by
WHERE ch.status = 'unreviewed' AND ch.merged_into IS NULL AND NOT ch.is_original AND c.kind = 'media'
ORDER BY ch.created_at, ch.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: ListSimilarCharacters :many
SELECT src.id AS source_id, s.id, s.name::text AS name
FROM characters src
CROSS JOIN LATERAL (
    SELECT o.id, o.name
    FROM characters o
    WHERE o.category_id = src.category_id AND o.merged_into IS NULL AND NOT o.is_original
      AND o.id <> src.id AND o.name::text % src.name::text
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

-- name: ListStoriesInCategory :many
SELECT f.id, f.user_id, f.title
FROM fanfic_categories fc
JOIN fanfics f ON f.id = fc.fanfic_id
WHERE fc.category_id = $1;

-- name: DeleteCategory :exec
DELETE FROM categories WHERE id = $1;

-- name: ApproveCharacter :execrows
UPDATE characters SET status = 'reviewed'
WHERE id = $1 AND NOT is_original AND merged_into IS NULL;

-- name: RenameCharacter :execrows
UPDATE characters SET name = sqlc.arg(name)
WHERE id = sqlc.arg(id) AND NOT is_original AND merged_into IS NULL;

-- name: MoveCharacter :execrows
UPDATE characters SET category_id = sqlc.arg(category_id)
WHERE id = sqlc.arg(id) AND NOT is_original AND merged_into IS NULL;

-- name: ListStoriesWithCharacter :many
SELECT f.id, f.user_id, f.title
FROM fanfic_characters fc
JOIN fanfics f ON f.id = fc.fanfic_id
WHERE fc.character_id = $1;

-- name: DeleteCharacter :exec
DELETE FROM characters WHERE id = $1;

-- name: FindMediaCategoryByName :one
SELECT c.id
FROM categories c
WHERE c.kind = 'media' AND c.merged_into IS NULL
  AND (sqlc.arg(media_type)::text = '' OR c.media_type = sqlc.arg(media_type)::text)
  AND (c.name = sqlc.arg(name)::citext
       OR EXISTS (SELECT 1 FROM category_aliases a WHERE a.category_id = c.id AND a.alias = sqlc.arg(name)::citext))
ORDER BY (c.status = 'reviewed') DESC, c.created_at
LIMIT 1;

-- name: FindCharacterByName :one
SELECT ch.id
FROM characters ch
WHERE ch.category_id = ANY(sqlc.arg(category_ids)::uuid[]) AND ch.merged_into IS NULL
  AND (ch.name = sqlc.arg(name)::citext
       OR EXISTS (SELECT 1 FROM character_aliases a WHERE a.character_id = ch.id AND a.alias = sqlc.arg(name)::citext))
ORDER BY ch.is_original, (ch.status = 'reviewed') DESC, ch.created_at
LIMIT 1;
