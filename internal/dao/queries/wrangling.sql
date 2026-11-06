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
