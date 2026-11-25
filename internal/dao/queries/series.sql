-- name: CreateSeries :one
INSERT INTO series (user_id, title, summary, cover_caption, is_complete)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: UpdateSeries :execrows
UPDATE series SET title = $2, summary = $3, cover_caption = $4, is_complete = $5, updated_at = NOW()
WHERE id = $1;

-- name: DeleteSeries :execrows
DELETE FROM series WHERE id = $1;

-- name: UpdateSeriesCover :execrows
UPDATE series SET cover_image_url = $2, updated_at = NOW()
WHERE id = $1;

-- name: GetSeries :one
SELECT s.id, s.user_id, s.title, s.summary, s.cover_image_url, s.cover_caption, s.is_complete, s.created_at, s.updated_at,
       u.username, u.display_name,
       ARRAY(SELECT sf.fanfic_id FROM series_fanfics sf WHERE sf.series_id = s.id ORDER BY sf.position)::uuid[] AS fanfic_ids,
       ARRAY(SELECT sf.fanfic_id FROM series_fanfics sf JOIN fanfics f ON f.id = sf.fanfic_id
             WHERE sf.series_id = s.id AND f.visibility = 'unlisted' ORDER BY sf.position)::uuid[] AS unlisted_fanfic_ids
FROM series s
JOIN users u ON u.id = s.user_id
WHERE s.id = $1;

-- name: ListUserSeries :many
SELECT s.id, s.user_id, s.title, s.summary, s.cover_image_url, s.is_complete, s.created_at, s.updated_at,
       u.username, u.display_name, visible.story_count, visible.hidden_count,
       COUNT(*) OVER ()::int AS total
FROM series s
JOIN users u ON u.id = s.user_id
CROSS JOIN LATERAL (
    SELECT COUNT(*) FILTER (WHERE reader_sees_story(f.user_id, f.rating, f.language, sqlc.arg(viewer_id)::uuid,
                                                    sqlc.arg(hides_mature)::boolean, sqlc.arg(languages)::text[]))::int AS story_count,
           COUNT(*) FILTER (WHERE NOT reader_sees_story(f.user_id, f.rating, f.language, sqlc.arg(viewer_id)::uuid,
                                                        sqlc.arg(hides_mature)::boolean, sqlc.arg(languages)::text[]))::int AS hidden_count
    FROM series_fanfics sf
    JOIN fanfics f ON f.id = sf.fanfic_id
    WHERE sf.series_id = s.id
      AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, sqlc.arg(viewer_id)::uuid, TRUE, sqlc.arg(blocked)::uuid[])
      AND story_listed(f.user_id, f.visibility, sqlc.arg(viewer_id)::uuid)
) visible
WHERE s.user_id = sqlc.arg(user_id)::uuid
  AND (s.user_id = sqlc.arg(viewer_id)::uuid OR visible.story_count + visible.hidden_count > 0)
  AND (sqlc.arg(search)::text = ''
       OR s.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR s.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text))
ORDER BY s.updated_at DESC, s.id
LIMIT sqlc.arg(row_limit)::int OFFSET sqlc.arg(row_offset)::int;

-- name: ListFanficSeries :many
SELECT s.id, s.title,
       COUNT(*) FILTER (WHERE other.position <= sf.position)::int AS position,
       COUNT(*)::int AS part_count
FROM series_fanfics sf
JOIN series s ON s.id = sf.series_id
JOIN series_fanfics other ON other.series_id = s.id
JOIN fanfics f ON f.id = other.fanfic_id
WHERE sf.fanfic_id = sqlc.arg(fanfic_id)::uuid
  AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, sqlc.arg(viewer_id)::uuid, TRUE, sqlc.arg(blocked)::uuid[])
  AND (other.fanfic_id = sf.fanfic_id OR story_listed(f.user_id, f.visibility, sqlc.arg(viewer_id)::uuid))
GROUP BY s.id, s.title, sf.position
ORDER BY s.title;

-- name: AppendSeriesFanfic :execrows
INSERT INTO series_fanfics (series_id, fanfic_id, position)
SELECT $1, $2, COALESCE(MAX(position), 0) + 1 FROM series_fanfics WHERE series_id = $1
ON CONFLICT (series_id, fanfic_id) DO NOTHING;

-- name: RemoveSeriesFanfic :execrows
DELETE FROM series_fanfics WHERE series_id = $1 AND fanfic_id = $2;

-- name: RenumberSeries :exec
UPDATE series_fanfics sf SET position = ordered.n
FROM (
    SELECT fanfic_id, ROW_NUMBER() OVER (ORDER BY position)::int AS n
    FROM series_fanfics WHERE series_id = $1
) ordered
WHERE sf.series_id = $1 AND sf.fanfic_id = ordered.fanfic_id AND sf.position <> ordered.n;

-- name: SetSeriesFanficPosition :exec
UPDATE series_fanfics SET position = $3 WHERE series_id = $1 AND fanfic_id = $2;

-- name: TouchSeries :exec
UPDATE series SET updated_at = NOW() WHERE id = $1;
