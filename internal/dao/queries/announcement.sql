-- name: ListAnnouncements :many
SELECT a.id, a.author_id, a.title, a.body, a.pinned, a.created_at, a.updated_at,
       COALESCE(u.username, '')::text AS author_username,
       COALESCE(u.display_name, '')::text AS author_display_name,
       COALESCE(u.avatar_url, '')::text AS author_avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       COALESCE((SELECT t.comment_count FROM comment_thread_counts t WHERE t.thread = 'announcement_comments' AND t.target_id = a.id), 0)::int AS comment_count,
       COUNT(*) OVER ()::int AS total
FROM announcements a
LEFT JOIN users u ON u.id = a.author_id
LEFT JOIN user_roles r ON r.user_id = a.author_id
ORDER BY a.pinned DESC, a.created_at DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: GetAnnouncement :one
SELECT a.id, a.author_id, a.title, a.body, a.pinned, a.created_at, a.updated_at,
       COALESCE(u.username, '')::text AS author_username,
       COALESCE(u.display_name, '')::text AS author_display_name,
       COALESCE(u.avatar_url, '')::text AS author_avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       COALESCE((SELECT t.comment_count FROM comment_thread_counts t WHERE t.thread = 'announcement_comments' AND t.target_id = a.id), 0)::int AS comment_count
FROM announcements a
LEFT JOIN users u ON u.id = a.author_id
LEFT JOIN user_roles r ON r.user_id = a.author_id
WHERE a.id = $1;

-- name: GetLatestAnnouncement :one
SELECT a.id, a.author_id, a.title, a.body, a.pinned, a.created_at, a.updated_at,
       COALESCE(u.username, '')::text AS author_username,
       COALESCE(u.display_name, '')::text AS author_display_name,
       COALESCE(u.avatar_url, '')::text AS author_avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       COALESCE((SELECT t.comment_count FROM comment_thread_counts t WHERE t.thread = 'announcement_comments' AND t.target_id = a.id), 0)::int AS comment_count
FROM announcements a
LEFT JOIN users u ON u.id = a.author_id
LEFT JOIN user_roles r ON r.user_id = a.author_id
ORDER BY a.pinned DESC, a.created_at DESC
LIMIT 1;

-- name: CreateAnnouncement :one
INSERT INTO announcements (author_id, title, body)
VALUES (sqlc.arg(author_id), sqlc.arg(title), sqlc.arg(body))
RETURNING id;

-- name: UpdateAnnouncement :execrows
UPDATE announcements SET title = $2, body = $3, updated_at = NOW() WHERE id = $1;

-- name: SetAnnouncementPinned :execrows
UPDATE announcements SET pinned = $2 WHERE id = $1;

-- name: DeleteAnnouncement :execrows
DELETE FROM announcements WHERE id = $1;
