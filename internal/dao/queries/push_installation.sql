-- name: CreatePushInstallation :exec
INSERT INTO push_installations (installation_id, session_token) VALUES ($1, $2)
ON CONFLICT (installation_id) DO UPDATE SET session_token = EXCLUDED.session_token;

-- name: DeletePushInstallationsFor :exec
DELETE FROM push_installations WHERE installation_id = $1 OR session_token = $2;

-- name: ListPushInstallations :many
SELECT p.installation_id, s.user_id
FROM push_installations p
JOIN sessions s ON s.token = p.session_token
WHERE s.user_id = ANY(sqlc.arg(user_ids)::uuid[]) AND s.expires_at > NOW();

-- name: DeletePushInstallations :exec
DELETE FROM push_installations WHERE installation_id = ANY(sqlc.arg(installation_ids)::text[]);
