-- name: CreateFanficChapterComment :one
WITH ins AS (
    INSERT INTO fanfic_chapter_comments (chapter_id, parent_id, user_id, body)
    VALUES ($1, $2, $3, $4)
    RETURNING id, chapter_id, parent_id, user_id, body, created_at, updated_at
)
SELECT c.id, c.chapter_id::text AS entity_id, c.parent_id, c.user_id, c.body, c.created_at, c.updated_at,
       u.username, u.display_name, u.avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       (u.banned_at IS NOT NULL)::boolean AS author_banned
FROM ins c
JOIN users u ON c.user_id = u.id
LEFT JOIN user_roles r ON r.user_id = c.user_id;

-- name: UpdateFanficChapterComment :execrows
UPDATE fanfic_chapter_comments
SET body = $1, updated_at = NOW()
WHERE id = $2 AND ($3::boolean OR user_id = $4);

-- name: DeleteFanficChapterComment :execrows
DELETE FROM fanfic_chapter_comments
WHERE id = $1 AND ($2::boolean OR user_id = $3);

-- name: CountFanficChapterComments :one
SELECT (-(SELECT COUNT(*) FROM fanfic_chapter_comments c
           WHERE c.chapter_id = $1 AND c.parent_id IS NULL
             AND $2::text <> '' AND c.user_id = ANY(string_to_array($2::text, ',')::uuid[]))
        + COALESCE((SELECT t.root_count FROM comment_thread_counts t WHERE t.thread = 'fanfic_chapter_comments' AND t.target_id = $1), 0))::bigint;

-- name: ListFanficChapterCommentReplies :many
WITH RECURSIVE tree AS (
    SELECT child.id FROM fanfic_chapter_comments child
    WHERE child.parent_id = ANY(string_to_array(sqlc.arg(root_ids)::text, ',')::uuid[])
    UNION ALL
    SELECT child.id FROM fanfic_chapter_comments child JOIN tree t ON child.parent_id = t.id
)
SELECT c.id, c.chapter_id::text AS entity_id, c.parent_id, c.user_id, c.body, c.created_at, c.updated_at,
       u.username, u.display_name, u.avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       (u.banned_at IS NOT NULL)::boolean AS author_banned,
       (SELECT COUNT(*) FROM fanfic_chapter_comment_likes lc WHERE lc.comment_id = c.id) AS like_count,
       EXISTS(SELECT 1 FROM fanfic_chapter_comment_likes lu WHERE lu.comment_id = c.id AND lu.user_id = sqlc.arg(viewer_id)) AS user_liked
FROM tree
JOIN fanfic_chapter_comments c ON c.id = tree.id
JOIN users u ON c.user_id = u.id
LEFT JOIN user_roles r ON r.user_id = c.user_id
WHERE (sqlc.arg(exclude_user_ids)::text = '' OR c.user_id <> ALL(string_to_array(sqlc.arg(exclude_user_ids)::text, ',')::uuid[]))
ORDER BY c.created_at DESC, c.id DESC;

-- name: ListFanficChapterComments :many
SELECT c.id, c.chapter_id::text AS entity_id, c.parent_id, c.user_id, c.body, c.created_at, c.updated_at,
       u.username, u.display_name, u.avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       (u.banned_at IS NOT NULL)::boolean AS author_banned,
       (SELECT COUNT(*) FROM fanfic_chapter_comment_likes lc WHERE lc.comment_id = c.id) AS like_count,
       EXISTS(SELECT 1 FROM fanfic_chapter_comment_likes lu WHERE lu.comment_id = c.id AND lu.user_id = $1) AS user_liked
FROM fanfic_chapter_comments c
JOIN users u ON c.user_id = u.id
LEFT JOIN user_roles r ON r.user_id = c.user_id
WHERE c.chapter_id = $2
  AND c.parent_id IS NULL
  AND ($3::text = '' OR c.user_id <> ALL(string_to_array($3::text, ',')::uuid[]))
ORDER BY c.created_at DESC, c.id DESC
LIMIT $4 OFFSET $5;

-- name: GetFanficChapterCommentByID :one
SELECT c.id, c.chapter_id::text AS entity_id, c.parent_id, c.user_id, c.body, c.created_at, c.updated_at,
       u.username, u.display_name, u.avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       (u.banned_at IS NOT NULL)::boolean AS author_banned
FROM fanfic_chapter_comments c
JOIN users u ON c.user_id = u.id
LEFT JOIN user_roles r ON r.user_id = c.user_id
WHERE c.id = $1;

-- name: GetFanficChapterCommentTargetOwner :one
SELECT COALESCE(user_id, '00000000-0000-0000-0000-000000000000')::uuid AS owner_id,
       anonymous::boolean AS owner_anonymous
FROM fanfic_chapter_authors WHERE id = $1;

-- name: LikeFanficChapterComment :exec
INSERT INTO fanfic_chapter_comment_likes (user_id, comment_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: UnlikeFanficChapterComment :exec
DELETE FROM fanfic_chapter_comment_likes WHERE user_id = $1 AND comment_id = $2;

-- name: ListFanficChapterCommentLikers :many
SELECT u.id, u.username, u.display_name, u.avatar_url,
       COALESCE(r.role, '')::text AS role
FROM fanfic_chapter_comment_likes lk
JOIN users u ON lk.user_id = u.id
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE lk.comment_id = sqlc.arg(comment_id)
  AND (sqlc.arg(exclude_user_ids)::text = '' OR lk.user_id <> ALL(string_to_array(sqlc.arg(exclude_user_ids)::text, ',')::uuid[]))
ORDER BY u.display_name, u.username, u.id
LIMIT sqlc.arg(row_limit)::int OFFSET sqlc.arg(row_offset)::int;

-- name: CountFanficChapterCommentLikers :one
SELECT COUNT(*)
FROM fanfic_chapter_comment_likes lk
WHERE lk.comment_id = sqlc.arg(comment_id)
  AND (sqlc.arg(exclude_user_ids)::text = '' OR lk.user_id <> ALL(string_to_array(sqlc.arg(exclude_user_ids)::text, ',')::uuid[]));

-- name: AddFanficChapterCommentMedia :one
INSERT INTO fanfic_chapter_comment_media (comment_id, media_url, filename, sort_order, is_spoiler)
VALUES ($1, $2, $3, COALESCE((SELECT MAX(m.sort_order) + 1 FROM fanfic_chapter_comment_media m WHERE m.comment_id = $1), $4::int), $5)
RETURNING id;

-- name: GetFanficChapterCommentMedia :many
SELECT id, comment_id, media_url, COALESCE(filename, '')::text AS filename, sort_order, is_spoiler
FROM fanfic_chapter_comment_media
WHERE comment_id = $1
ORDER BY sort_order;

-- name: GetFanficChapterCommentMediaBatch :many
SELECT id, comment_id, media_url, COALESCE(filename, '')::text AS filename, sort_order, is_spoiler
FROM fanfic_chapter_comment_media
WHERE comment_id = ANY(string_to_array($1::text, ',')::uuid[])
ORDER BY sort_order;

-- name: CollectFanficChapterCommentMediaPaths :many
SELECT m.media_url
FROM fanfic_chapter_comment_media m
JOIN fanfic_chapter_comments cm ON cm.id = m.comment_id
WHERE cm.chapter_id = $1;

-- name: DeleteAllFanficChapterComments :exec
DELETE FROM fanfic_chapter_comments WHERE chapter_id = $1;

-- name: CollectSingleFanficChapterCommentMediaPaths :many
WITH RECURSIVE tree AS (
    SELECT root.id FROM fanfic_chapter_comments root WHERE root.id = $1
    UNION ALL
    SELECT child.id FROM fanfic_chapter_comments child JOIN tree t ON child.parent_id = t.id
)
SELECT m.media_url
FROM fanfic_chapter_comment_media m
JOIN tree ON tree.id = m.comment_id;
