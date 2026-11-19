-- name: CreateSession :exec
INSERT INTO sessions (token, user_id, expires_at) VALUES ($1, $2, $3);

-- name: GetSessionUser :one
SELECT sqlc.embed(u), COALESCE(r.role, '')::text AS role,
       COALESCE((SELECT us.settings FROM user_settings us WHERE us.user_id = u.id), '{}'::jsonb)::jsonb AS settings,
       ARRAY(SELECT rp.permission FROM role_permissions rp WHERE rp.role = r.role ORDER BY rp.permission)::text[] AS role_permissions
FROM sessions s
JOIN users u ON u.id = s.user_id
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE s.token = $1 AND s.expires_at > NOW();

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token = $1;

-- name: DeleteSessionsForUser :exec
DELETE FROM sessions WHERE user_id = $1;

-- name: DeleteSessionsForUserExcept :exec
DELETE FROM sessions WHERE user_id = $1 AND token <> $2;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions WHERE expires_at < $1;
