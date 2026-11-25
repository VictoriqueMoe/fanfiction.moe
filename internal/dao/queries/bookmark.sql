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
SELECT COUNT(*) FILTER (WHERE reader_sees_story(f.user_id, f.rating, f.language, sqlc.arg(viewer_id)::uuid, sqlc.arg(hides_mature)::boolean, '{}'::text[]))::int AS shown,
       COUNT(*) FILTER (WHERE NOT reader_sees_story(f.user_id, f.rating, f.language, sqlc.arg(viewer_id)::uuid, sqlc.arg(hides_mature)::boolean, '{}'::text[]))::int AS hidden
FROM bookmarks b
JOIN fanfics f ON f.id = b.fanfic_id
WHERE b.user_id = sqlc.arg(user_id)
  AND (sqlc.arg(include_private)::boolean OR NOT b.is_private)
  AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, sqlc.arg(viewer_id)::uuid, TRUE, sqlc.arg(blocked)::uuid[])
  AND (b.user_id = sqlc.arg(viewer_id)::uuid OR story_listed(f.user_id, f.visibility, sqlc.arg(viewer_id)::uuid))
  AND (sqlc.arg(search)::text = ''
       OR f.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR f.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text));

-- name: ListUserBookmarks :many
SELECT b.user_id, b.fanfic_id, b.notes, b.is_private, b.is_rec, b.created_at, b.updated_at
FROM bookmarks b
JOIN fanfics f ON f.id = b.fanfic_id
WHERE b.user_id = sqlc.arg(user_id)
  AND (sqlc.arg(include_private)::boolean OR NOT b.is_private)
  AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, sqlc.arg(viewer_id)::uuid, TRUE, sqlc.arg(blocked)::uuid[])
  AND (b.user_id = sqlc.arg(viewer_id)::uuid OR story_listed(f.user_id, f.visibility, sqlc.arg(viewer_id)::uuid))
  AND reader_sees_story(f.user_id, f.rating, f.language, sqlc.arg(viewer_id)::uuid, sqlc.arg(hides_mature)::boolean, '{}'::text[])
  AND (sqlc.arg(search)::text = ''
       OR f.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR f.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text))
ORDER BY b.created_at DESC
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);
