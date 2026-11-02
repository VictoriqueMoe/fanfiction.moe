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
       COALESCE(u.overview, '')::text AS universe_overview
FROM categories c
LEFT JOIN universes u ON u.id = c.universe_id
LEFT JOIN users o ON o.id = u.owner_id
WHERE c.id = $1;

-- name: ListCategoriesByIDs :many
SELECT c.id, c.kind, c.media_type, c.universe_id, c.name::text AS name, c.status, c.merged_into, c.created_at,
       u.owner_id AS universe_owner_id,
       COALESCE(o.username, '')::text AS universe_owner_username,
       COALESCE(u.overview, '')::text AS universe_overview
FROM categories c
LEFT JOIN universes u ON u.id = c.universe_id
LEFT JOIN users o ON o.id = u.owner_id
WHERE c.id = ANY(sqlc.arg(ids)::uuid[]);

-- name: ListCategoryAliases :many
SELECT category_id, alias::text AS alias FROM category_aliases
WHERE category_id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY alias;

-- name: SearchCategories :many
WITH names AS (
    SELECT c.id AS category_id, c.name::text AS label FROM categories c
    WHERE c.merged_into IS NULL
      AND (sqlc.arg(kind)::text = '' OR c.kind = sqlc.arg(kind)::text)
      AND (sqlc.arg(media_type)::text = '' OR c.media_type = sqlc.arg(media_type)::text)
    UNION ALL
    SELECT a.category_id, a.alias::text FROM category_aliases a
    JOIN categories c ON c.id = a.category_id
    WHERE c.merged_into IS NULL
      AND (sqlc.arg(kind)::text = '' OR c.kind = sqlc.arg(kind)::text)
      AND (sqlc.arg(media_type)::text = '' OR c.media_type = sqlc.arg(media_type)::text)
),
ranked AS (
    SELECT n.category_id,
           MIN(CASE
               WHEN fold_name(n.label) = fold_name(sqlc.arg(query)::text) THEN 0
               WHEN starts_with(fold_name(n.label), fold_name(sqlc.arg(query)::text)) THEN 1
               WHEN EXISTS (SELECT 1 FROM unnest(name_words(n.label)) w WHERE starts_with(w, fold_name(sqlc.arg(query)::text))) THEN 2
               WHEN similarity(fold_name(n.label), fold_name(sqlc.arg(query)::text)) >= 0.3 THEN 3
           END)::int AS rank
    FROM names n
    WHERE fold_name(n.label) LIKE '%' || fold_name(sqlc.arg(query)::text) || '%'
       OR fold_name(n.label) % fold_name(sqlc.arg(query)::text)
    GROUP BY n.category_id
)
SELECT c.id, c.kind, c.media_type, c.name::text AS name, c.status, r.rank
FROM ranked r
JOIN categories c ON c.id = r.category_id
WHERE r.rank IS NOT NULL
ORDER BY r.rank, c.name
LIMIT sqlc.arg(row_limit)::int;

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
       COALESCE(o.username, '')::text AS owner_username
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
       COALESCE(o.username, '')::text AS owner_username
FROM characters ch
LEFT JOIN users o ON o.id = ch.owner_id
WHERE ch.id = $1;

-- name: ListCharactersByIDs :many
SELECT ch.id, ch.category_id, ch.name::text AS name, ch.is_original, ch.owner_id, ch.status, ch.merged_into,
       COALESCE(o.username, '')::text AS owner_username
FROM characters ch
LEFT JOIN users o ON o.id = ch.owner_id
WHERE ch.id = ANY(sqlc.arg(ids)::uuid[]);

-- name: SearchCharacters :many
WITH names AS (
    SELECT ch.id AS character_id, ch.name::text AS label FROM characters ch
    WHERE ch.category_id = ANY(sqlc.arg(category_ids)::uuid[]) AND ch.merged_into IS NULL
    UNION ALL
    SELECT a.character_id, a.alias::text FROM character_aliases a
    JOIN characters ch ON ch.id = a.character_id
    WHERE ch.category_id = ANY(sqlc.arg(category_ids)::uuid[]) AND ch.merged_into IS NULL
),
ranked AS (
    SELECT n.character_id,
           MIN(CASE
               WHEN fold_name(n.label) = fold_name(sqlc.arg(query)::text) THEN 0
               WHEN starts_with(fold_name(n.label), fold_name(sqlc.arg(query)::text)) THEN 1
               WHEN EXISTS (SELECT 1 FROM unnest(name_words(n.label)) w WHERE starts_with(w, fold_name(sqlc.arg(query)::text))) THEN 2
               WHEN similarity(fold_name(n.label), fold_name(sqlc.arg(query)::text)) >= 0.3 THEN 3
           END)::int AS rank
    FROM names n
    WHERE fold_name(n.label) LIKE '%' || fold_name(sqlc.arg(query)::text) || '%'
       OR fold_name(n.label) % fold_name(sqlc.arg(query)::text)
    GROUP BY n.character_id
)
SELECT ch.id, ch.category_id, ch.name::text AS name, ch.is_original, ch.status, r.rank
FROM ranked r
JOIN characters ch ON ch.id = r.character_id
WHERE r.rank IS NOT NULL
ORDER BY r.rank, ch.name
LIMIT sqlc.arg(row_limit)::int;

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
