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

-- name: FindCharacterByName :one
SELECT ch.id
FROM characters ch
WHERE ch.category_id = ANY(sqlc.arg(category_ids)::uuid[]) AND ch.merged_into IS NULL
  AND (ch.name = sqlc.arg(name)::citext
       OR EXISTS (SELECT 1 FROM character_aliases a WHERE a.character_id = ch.id AND a.alias = sqlc.arg(name)::citext))
ORDER BY ch.is_original, (ch.status = 'reviewed') DESC, ch.created_at
LIMIT 1;
