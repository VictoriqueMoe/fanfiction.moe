-- name: ListLorePages :many
SELECT id, category_id, title, position, updated_at
FROM lore_pages
WHERE category_id = $1
ORDER BY position;

-- name: GetLorePage :one
SELECT lp.id, lp.category_id, lp.title, lp.body, lp.position, lp.created_at, lp.updated_at,
       c.name::text AS universe_name, u.owner_id,
       COALESCE((SELECT json_build_object('ID', p.id, 'Title', p.title, 'Position', p.position, 'UpdatedAt', p.updated_at)
                 FROM lore_pages p
                 WHERE p.category_id = lp.category_id AND p.position < lp.position
                 ORDER BY p.position DESC
                 LIMIT 1), 'null')::json AS previous,
       COALESCE((SELECT json_build_object('ID', n.id, 'Title', n.title, 'Position', n.position, 'UpdatedAt', n.updated_at)
                 FROM lore_pages n
                 WHERE n.category_id = lp.category_id AND n.position > lp.position
                 ORDER BY n.position
                 LIMIT 1), 'null')::json AS next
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
