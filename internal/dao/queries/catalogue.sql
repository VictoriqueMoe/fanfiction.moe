-- name: GetCatalogueSeedVersion :one
SELECT version FROM catalogue_seeds WHERE media_type = $1;

-- name: SetCatalogueSeedVersion :exec
INSERT INTO catalogue_seeds (media_type, version) VALUES ($1, $2)
ON CONFLICT (media_type) DO UPDATE SET version = EXCLUDED.version, applied_at = NOW();

-- name: UpsertSeedFandom :one
INSERT INTO categories (kind, media_type, name, status)
VALUES ('media', sqlc.arg(media_type)::text, sqlc.arg(name)::text, 'reviewed')
ON CONFLICT (media_type, name) WHERE kind = 'media' AND merged_into IS NULL
DO UPDATE SET status = 'reviewed'
RETURNING id;

-- name: AddSeedFandomAliases :exec
INSERT INTO category_aliases (category_id, alias)
SELECT sqlc.arg(category_id)::uuid, alias
FROM unnest(sqlc.arg(aliases)::text[]) AS alias
ON CONFLICT DO NOTHING;

-- name: UpsertSeedCharacters :many
INSERT INTO characters (category_id, name, status)
SELECT sqlc.arg(category_id)::uuid, character_name, 'reviewed'
FROM unnest(sqlc.arg(names)::text[]) AS character_name
ON CONFLICT (category_id, name) WHERE merged_into IS NULL AND NOT is_original
DO UPDATE SET status = 'reviewed'
RETURNING id, name::text AS name;

-- name: AddSeedCharacterAliases :exec
INSERT INTO character_aliases (character_id, alias)
SELECT (sqlc.arg(character_ids)::uuid[])[i], (sqlc.arg(aliases)::text[])[i]
FROM generate_subscripts(sqlc.arg(aliases)::text[], 1) AS i
ON CONFLICT DO NOTHING;
