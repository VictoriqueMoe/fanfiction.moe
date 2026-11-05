-- name: AddKudos :execrows
INSERT INTO kudos (fanfic_id, user_id) VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemoveKudos :execrows
DELETE FROM kudos WHERE fanfic_id = $1 AND user_id = $2;

-- name: HasKudos :one
SELECT EXISTS (SELECT 1 FROM kudos WHERE fanfic_id = $1 AND user_id = $2);
