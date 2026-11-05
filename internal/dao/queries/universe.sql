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
ORDER BY u.updated_at DESC, c.name
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: ListLorePages :many
SELECT id, category_id, title, position, updated_at
FROM lore_pages
WHERE category_id = $1
ORDER BY position;

-- name: GetLorePage :one
SELECT lp.id, lp.category_id, lp.title, lp.body, lp.position, lp.created_at, lp.updated_at,
       c.name::text AS universe_name, u.owner_id
FROM lore_pages lp
JOIN categories c ON c.id = lp.category_id
JOIN universes u ON u.id = c.universe_id
WHERE lp.id = $1;

-- name: CreateLorePage :one
INSERT INTO lore_pages (category_id, title, body, position)
SELECT sqlc.arg(category_id), sqlc.arg(title), sqlc.arg(body), COALESCE(MAX(position), 0) + 1
FROM lore_pages WHERE category_id = sqlc.arg(category_id)
RETURNING id;

-- name: UpdateLorePage :execrows
UPDATE lore_pages SET title = $2, body = $3, updated_at = NOW() WHERE id = $1;

-- name: DeleteLorePage :execrows
DELETE FROM lore_pages WHERE id = $1;

-- name: RenumberLorePages :exec
UPDATE lore_pages lp SET position = ordered.n
FROM (
    SELECT page.id, ROW_NUMBER() OVER (ORDER BY page.position)::int AS n
    FROM lore_pages page WHERE page.category_id = sqlc.arg(category_id)
) ordered
WHERE lp.id = ordered.id AND lp.position <> ordered.n;

-- name: SetLorePagePosition :exec
UPDATE lore_pages SET position = $3 WHERE category_id = $1 AND id = $2;

-- name: UpdateCharacterProfile :execrows
UPDATE characters SET description = $2, backstory = $3, is_open = $4, updated_at = NOW() WHERE id = $1;

-- name: SetCharacterImage :exec
UPDATE characters SET image_url = $2, image_thumbnail_url = $3, updated_at = NOW() WHERE id = $1;

-- name: GetCharacterBackstory :one
SELECT backstory FROM characters WHERE id = $1;

-- name: ListCharacterRelationships :many
SELECT r.character_id, r.related_id, r.label,
       a.name::text AS character_name, b.name::text AS related_name
FROM character_relationships r
JOIN characters a ON a.id = r.character_id
JOIN characters b ON b.id = r.related_id
WHERE r.character_id = $1 OR r.related_id = $1
ORDER BY r.label, b.name;

-- name: DeleteCharacterRelationships :exec
DELETE FROM character_relationships WHERE character_id = $1;

-- name: AddCharacterRelationship :exec
INSERT INTO character_relationships (character_id, related_id, label) VALUES ($1, $2, $3);
