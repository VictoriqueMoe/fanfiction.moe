-- name: ListInspirationLinks :many
SELECT f.id, f.title, f.user_id, u.username, u.display_name, f.status, f.visibility, f.anonymous, 'from'::text AS direction
FROM fanfic_inspirations fi
JOIN fanfics f ON f.id = fi.inspired_by_id
JOIN users u ON u.id = f.user_id
WHERE fi.fanfic_id = sqlc.arg(fanfic_id);

-- name: ListInspiredStories :many
SELECT f.id, f.title, f.user_id, u.username, u.display_name, f.anonymous
FROM fanfic_inspirations fi
JOIN fanfics f ON f.id = fi.fanfic_id
JOIN users u ON u.id = f.user_id
WHERE fi.inspired_by_id = sqlc.arg(fanfic_id)
  AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, sqlc.arg(viewer_id)::uuid, TRUE, sqlc.arg(blocked)::uuid[])
  AND story_listed(f.user_id, f.visibility, sqlc.arg(viewer_id)::uuid)
  AND reader_sees_story(f.user_id, f.rating, f.language, sqlc.arg(viewer_id)::uuid, sqlc.arg(hides_mature)::boolean, sqlc.arg(languages)::text[])
ORDER BY fi.created_at DESC, f.id
LIMIT sqlc.arg(row_limit)::int OFFSET sqlc.arg(row_offset)::int;

-- name: CountInspiredStories :one
SELECT COUNT(*) FILTER (WHERE reader_sees_story(f.user_id, f.rating, f.language, sqlc.arg(viewer_id)::uuid, sqlc.arg(hides_mature)::boolean, sqlc.arg(languages)::text[]))::int AS shown,
       COUNT(*) FILTER (WHERE NOT reader_sees_story(f.user_id, f.rating, f.language, sqlc.arg(viewer_id)::uuid, sqlc.arg(hides_mature)::boolean, sqlc.arg(languages)::text[]))::int AS hidden
FROM fanfic_inspirations fi
JOIN fanfics f ON f.id = fi.fanfic_id
WHERE fi.inspired_by_id = sqlc.arg(fanfic_id)
  AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, sqlc.arg(viewer_id)::uuid, TRUE, sqlc.arg(blocked)::uuid[])
  AND story_listed(f.user_id, f.visibility, sqlc.arg(viewer_id)::uuid);

-- name: ListInspiredByIDs :many
SELECT inspired_by_id FROM fanfic_inspirations WHERE fanfic_id = $1;

-- name: DeleteInspiration :exec
DELETE FROM fanfic_inspirations WHERE fanfic_id = $1 AND inspired_by_id = $2;

-- name: AddInspiration :execrows
INSERT INTO fanfic_inspirations (fanfic_id, inspired_by_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;
