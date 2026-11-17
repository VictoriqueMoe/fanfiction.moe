-- name: ListSuggestions :many
SELECT s.id, s.author_id, s.body, s.status, s.resolved_at, s.edited_at, s.created_at,
       u.username AS author_username,
       u.display_name AS author_display_name,
       u.avatar_url AS author_avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       COALESCE((SELECT t.comment_count FROM comment_thread_counts t WHERE t.thread = 'suggestion_comments' AND t.target_id = s.id), 0)::int AS comment_count
FROM suggestions s
JOIN users u ON u.id = s.author_id
LEFT JOIN user_roles r ON r.user_id = s.author_id
WHERE sqlc.arg(status)::text = '' OR s.status = sqlc.arg(status)::text
ORDER BY s.created_at DESC, s.id DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: CountSuggestions :one
SELECT COALESCE((SELECT total FROM row_counts WHERE name = 'suggestions:' || sqlc.arg(status)::text), 0)::bigint;

-- name: GetSuggestion :one
SELECT s.id, s.author_id, s.body, s.status, s.resolved_at, s.edited_at, s.created_at,
       u.username AS author_username,
       u.display_name AS author_display_name,
       u.avatar_url AS author_avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       COALESCE((SELECT t.comment_count FROM comment_thread_counts t WHERE t.thread = 'suggestion_comments' AND t.target_id = s.id), 0)::int AS comment_count
FROM suggestions s
JOIN users u ON u.id = s.author_id
LEFT JOIN user_roles r ON r.user_id = s.author_id
WHERE s.id = $1;

-- name: CreateSuggestion :one
INSERT INTO suggestions (author_id, body)
VALUES (sqlc.arg(author_id), sqlc.arg(body))
RETURNING id;

-- name: UpdateSuggestionBody :execrows
UPDATE suggestions SET body = sqlc.arg(body), edited_at = NOW() WHERE id = sqlc.arg(id);

-- name: SetSuggestionStatus :execrows
UPDATE suggestions
SET status = sqlc.arg(status), resolved_by = sqlc.arg(resolved_by), resolved_at = NOW()
WHERE id = sqlc.arg(id);
