-- name: CreateSeries :one
INSERT INTO series (user_id, title, summary, is_complete)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: UpdateSeries :execrows
UPDATE series SET title = $2, summary = $3, is_complete = $4, updated_at = NOW()
WHERE id = $1;

-- name: DeleteSeries :execrows
DELETE FROM series WHERE id = $1;

-- name: GetSeries :one
SELECT s.id, s.user_id, s.title, s.summary, s.is_complete, s.created_at, s.updated_at,
       u.username, u.display_name
FROM series s
JOIN users u ON u.id = s.user_id
WHERE s.id = $1;

-- name: ListUserSeries :many
SELECT s.id, s.user_id, s.title, s.summary, s.is_complete, s.created_at, s.updated_at,
       u.username, u.display_name,
       (SELECT COUNT(*) FROM series_fanfics sf WHERE sf.series_id = s.id)::int AS story_count
FROM series s
JOIN users u ON u.id = s.user_id
WHERE s.user_id = $1
ORDER BY s.updated_at DESC;

-- name: ListSeriesFanficIDs :many
SELECT fanfic_id FROM series_fanfics WHERE series_id = $1 ORDER BY position;

-- name: ListFanficSeries :many
SELECT s.id, s.title, sf.position,
       (SELECT COUNT(*) FROM series_fanfics other WHERE other.series_id = s.id)::int AS part_count
FROM series_fanfics sf
JOIN series s ON s.id = sf.series_id
WHERE sf.fanfic_id = $1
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
