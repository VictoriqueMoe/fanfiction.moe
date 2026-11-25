-- name: CreateUniverseComment :one
WITH ins AS (
    INSERT INTO universe_comments (category_id, parent_id, user_id, body)
    VALUES ($1, $2, $3, $4)
    RETURNING id, category_id, parent_id, user_id, body, created_at, updated_at
)
SELECT c.id, c.category_id::text AS entity_id, c.parent_id, c.user_id, c.body, c.created_at, c.updated_at,
       u.username, u.display_name, u.avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       (u.banned_at IS NOT NULL)::boolean AS author_banned
FROM ins c
JOIN users u ON c.user_id = u.id
LEFT JOIN user_roles r ON r.user_id = c.user_id;

-- name: UpdateUniverseComment :execrows
UPDATE universe_comments
SET body = $1, updated_at = NOW()
WHERE id = $2 AND ($3::boolean OR user_id = $4);

-- name: DeleteUniverseComment :execrows
DELETE FROM universe_comments
WHERE id = $1 AND ($2::boolean OR user_id = $3);

-- name: CountUniverseComments :one
SELECT (-(SELECT COUNT(*) FROM universe_comments c
           WHERE c.category_id = $1 AND c.parent_id IS NULL
             AND $2::text <> '' AND c.user_id = ANY(string_to_array($2::text, ',')::uuid[]))
        + COALESCE((SELECT t.root_count FROM comment_thread_counts t WHERE t.thread = 'universe_comments' AND t.target_id = $1), 0))::bigint;

-- name: ListUniverseCommentReplies :many
WITH RECURSIVE tree AS (
    SELECT child.id FROM universe_comments child
    WHERE child.parent_id = ANY(string_to_array(sqlc.arg(root_ids)::text, ',')::uuid[])
    UNION ALL
    SELECT child.id FROM universe_comments child JOIN tree t ON child.parent_id = t.id
)
SELECT c.id, c.category_id::text AS entity_id, c.parent_id, c.user_id, c.body, c.created_at, c.updated_at,
       u.username, u.display_name, u.avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       (u.banned_at IS NOT NULL)::boolean AS author_banned,
       (SELECT COUNT(*) FROM universe_comment_likes lc WHERE lc.comment_id = c.id) AS like_count,
       EXISTS(SELECT 1 FROM universe_comment_likes lu WHERE lu.comment_id = c.id AND lu.user_id = sqlc.arg(viewer_id)) AS user_liked
FROM tree
JOIN universe_comments c ON c.id = tree.id
JOIN users u ON c.user_id = u.id
LEFT JOIN user_roles r ON r.user_id = c.user_id
WHERE (sqlc.arg(exclude_user_ids)::text = '' OR c.user_id <> ALL(string_to_array(sqlc.arg(exclude_user_ids)::text, ',')::uuid[]))
ORDER BY c.created_at DESC, c.id DESC;

-- name: ListUniverseComments :many
SELECT c.id, c.category_id::text AS entity_id, c.parent_id, c.user_id, c.body, c.created_at, c.updated_at,
       u.username, u.display_name, u.avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       (u.banned_at IS NOT NULL)::boolean AS author_banned,
       (SELECT COUNT(*) FROM universe_comment_likes lc WHERE lc.comment_id = c.id) AS like_count,
       EXISTS(SELECT 1 FROM universe_comment_likes lu WHERE lu.comment_id = c.id AND lu.user_id = $1) AS user_liked
FROM universe_comments c
JOIN users u ON c.user_id = u.id
LEFT JOIN user_roles r ON r.user_id = c.user_id
WHERE c.category_id = $2
  AND c.parent_id IS NULL
  AND ($3::text = '' OR c.user_id <> ALL(string_to_array($3::text, ',')::uuid[]))
ORDER BY c.created_at DESC, c.id DESC
LIMIT $4 OFFSET $5;

-- name: GetUniverseCommentByID :one
SELECT c.id, c.category_id::text AS entity_id, c.parent_id, c.user_id, c.body, c.created_at, c.updated_at,
       u.username, u.display_name, u.avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       (u.banned_at IS NOT NULL)::boolean AS author_banned
FROM universe_comments c
JOIN users u ON c.user_id = u.id
LEFT JOIN user_roles r ON r.user_id = c.user_id
WHERE c.id = $1;

-- name: GetUniverseCommentTargetOwner :one
SELECT COALESCE(user_id, '00000000-0000-0000-0000-000000000000')::uuid AS owner_id,
       FALSE::boolean AS owner_anonymous
FROM universe_owners WHERE id = $1;

-- name: LikeUniverseComment :exec
INSERT INTO universe_comment_likes (user_id, comment_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: UnlikeUniverseComment :exec
DELETE FROM universe_comment_likes WHERE user_id = $1 AND comment_id = $2;

-- name: ListUniverseCommentLikers :many
SELECT u.id, u.username, u.display_name, u.avatar_url,
       COALESCE(r.role, '')::text AS role
FROM universe_comment_likes lk
JOIN users u ON lk.user_id = u.id
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE lk.comment_id = sqlc.arg(comment_id)
  AND (sqlc.arg(exclude_user_ids)::text = '' OR lk.user_id <> ALL(string_to_array(sqlc.arg(exclude_user_ids)::text, ',')::uuid[]))
ORDER BY u.display_name, u.username, u.id
LIMIT sqlc.arg(row_limit)::int OFFSET sqlc.arg(row_offset)::int;

-- name: CountUniverseCommentLikers :one
SELECT COUNT(*)
FROM universe_comment_likes lk
WHERE lk.comment_id = sqlc.arg(comment_id)
  AND (sqlc.arg(exclude_user_ids)::text = '' OR lk.user_id <> ALL(string_to_array(sqlc.arg(exclude_user_ids)::text, ',')::uuid[]));

-- name: AddUniverseCommentMedia :one
INSERT INTO universe_comment_media (comment_id, media_url, filename, sort_order, is_spoiler)
VALUES ($1, $2, $3, COALESCE((SELECT MAX(m.sort_order) + 1 FROM universe_comment_media m WHERE m.comment_id = $1), $4::int), $5)
RETURNING id;

-- name: GetUniverseCommentMedia :many
SELECT id, comment_id, media_url, COALESCE(filename, '')::text AS filename, sort_order, is_spoiler
FROM universe_comment_media
WHERE comment_id = $1
ORDER BY sort_order;

-- name: GetUniverseCommentMediaBatch :many
SELECT id, comment_id, media_url, COALESCE(filename, '')::text AS filename, sort_order, is_spoiler
FROM universe_comment_media
WHERE comment_id = ANY(string_to_array($1::text, ',')::uuid[])
ORDER BY sort_order;

-- name: CollectUniverseCommentMediaPaths :many
SELECT m.media_url
FROM universe_comment_media m
JOIN universe_comments cm ON cm.id = m.comment_id
WHERE cm.category_id = $1;

-- name: DeleteAllUniverseComments :exec
DELETE FROM universe_comments WHERE category_id = $1;

-- name: CollectSingleUniverseCommentMediaPaths :many
WITH RECURSIVE tree AS (
    SELECT root.id FROM universe_comments root WHERE root.id = $1
    UNION ALL
    SELECT child.id FROM universe_comments child JOIN tree t ON child.parent_id = t.id
)
SELECT m.media_url
FROM universe_comment_media m
JOIN tree ON tree.id = m.comment_id;
