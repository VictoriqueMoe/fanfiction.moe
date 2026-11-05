-- name: UpsertBookmark :exec
INSERT INTO bookmarks (user_id, fanfic_id, notes, is_private, is_rec)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, fanfic_id) DO UPDATE SET
    notes = EXCLUDED.notes,
    is_private = EXCLUDED.is_private,
    is_rec = EXCLUDED.is_rec,
    updated_at = NOW();

-- name: DeleteBookmark :execrows
DELETE FROM bookmarks WHERE user_id = $1 AND fanfic_id = $2;

-- name: GetBookmark :one
SELECT user_id, fanfic_id, notes, is_private, is_rec, created_at, updated_at
FROM bookmarks WHERE user_id = $1 AND fanfic_id = $2;

-- name: CountUserBookmarks :one
SELECT COUNT(*) FROM bookmarks b
JOIN fanfics f ON f.id = b.fanfic_id
WHERE b.user_id = sqlc.arg(user_id)
  AND (sqlc.arg(include_private)::boolean OR NOT b.is_private)
  AND (f.status <> 'draft' OR f.user_id = sqlc.arg(viewer_id));

-- name: ListUserBookmarks :many
SELECT b.user_id, b.fanfic_id, b.notes, b.is_private, b.is_rec, b.created_at, b.updated_at
FROM bookmarks b
JOIN fanfics f ON f.id = b.fanfic_id
WHERE b.user_id = sqlc.arg(user_id)
  AND (sqlc.arg(include_private)::boolean OR NOT b.is_private)
  AND (f.status <> 'draft' OR f.user_id = sqlc.arg(viewer_id))
ORDER BY b.created_at DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);
