-- name: AddPendingCharacter :exec
INSERT INTO pending_characters (fanfic_id, category_id, name, pairing_group)
VALUES (sqlc.arg(fanfic_id)::uuid, sqlc.arg(category_id)::uuid, sqlc.arg(name)::text, sqlc.narg(pairing_group)::smallint)
ON CONFLICT (fanfic_id, name) DO NOTHING;

-- name: ListPendingCharactersIn :many
SELECT p.fanfic_id, p.name, p.pairing_group
FROM pending_characters p
JOIN categories c ON c.id = p.category_id
WHERE COALESCE(c.merged_into, c.id) = sqlc.arg(category_id)::uuid;

-- name: ListPendingCharactersOfFanfic :many
SELECT p.name
FROM pending_characters p
JOIN fanfics f ON f.id = p.fanfic_id
WHERE p.fanfic_id = sqlc.arg(fanfic_id)::uuid AND f.user_id = sqlc.arg(owner_id)::uuid
ORDER BY p.name;

-- name: DeletePendingCharacter :exec
DELETE FROM pending_characters WHERE fanfic_id = $1 AND name = $2;

-- name: DeletePendingCharactersOfFanfic :execrows
DELETE FROM pending_characters p
USING fanfics f
WHERE f.id = p.fanfic_id AND p.fanfic_id = sqlc.arg(fanfic_id)::uuid AND f.user_id = sqlc.arg(owner_id)::uuid;

-- name: AddFanficCharacterFromPending :execrows
INSERT INTO fanfic_characters (fanfic_id, character_id, position, pairing_group)
SELECT sqlc.arg(fanfic_id)::uuid, sqlc.arg(character_id)::uuid, COALESCE(MAX(fc.position) + 1, 0), sqlc.narg(pairing_group)::smallint
FROM fanfic_characters fc
WHERE fc.fanfic_id = sqlc.arg(fanfic_id)::uuid
HAVING COALESCE(MAX(fc.position) + 1, 0) <= 3
ON CONFLICT DO NOTHING;
