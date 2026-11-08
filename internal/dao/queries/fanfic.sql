-- name: CreateFanfic :one
INSERT INTO fanfics (user_id, title, summary, notes, rating, language, status, is_oneshot, visibility, allow_download, published_at)
VALUES (sqlc.arg(user_id), sqlc.arg(title), sqlc.arg(summary), sqlc.arg(notes), sqlc.arg(rating), sqlc.arg(language),
        sqlc.arg(status), sqlc.arg(is_oneshot), sqlc.arg(visibility), sqlc.arg(allow_download),
        CASE WHEN sqlc.arg(status)::text = 'draft' THEN NULL ELSE NOW() END)
RETURNING id;

-- name: GetUploadFanficID :one
SELECT f.id, f.user_id, f.status, f.visibility
FROM (
    SELECT f.id AS fanfic_id FROM fanfics f
    WHERE f.cover_image_url = sqlc.arg(url)::text OR f.cover_thumbnail_url = sqlc.arg(url)::text
    UNION ALL
    SELECT c.fanfic_id FROM fanfic_comment_media cm
    JOIN fanfic_comments c ON c.id = cm.comment_id
    WHERE cm.media_url = sqlc.arg(url)::text
    UNION ALL
    SELECT c.fanfic_id FROM fanfic_chapter_comment_media cm
    JOIN fanfic_chapter_comments c ON c.id = cm.comment_id
    WHERE cm.media_url = sqlc.arg(url)::text
) owner
JOIN fanfics f ON f.id = owner.fanfic_id
LIMIT 1;

-- name: GetFanficByID :one
SELECT f.id, f.user_id, f.title, f.summary, f.notes, f.rating, f.language, f.status, f.is_oneshot,
       f.visibility, f.allow_download, f.cover_image_url, f.cover_thumbnail_url,
       f.word_count, f.view_count, f.comment_count, f.kudos_count, f.bookmark_count,
       f.published_at, f.created_at, f.updated_at,
       u.username AS author_username,
       u.display_name AS author_display_name,
       u.avatar_url AS author_avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       (SELECT COUNT(*) FROM fanfic_chapters ch WHERE ch.fanfic_id = f.id)::bigint AS chapter_count,
       ARRAY(SELECT w.warning FROM fanfic_warnings w WHERE w.fanfic_id = f.id ORDER BY w.warning)::text[] AS warnings,
       ARRAY(SELECT g.genre FROM fanfic_genres g WHERE g.fanfic_id = f.id ORDER BY g.sort_order)::text[] AS genres,
       ARRAY(SELECT t.tag::text FROM fanfic_tags t WHERE t.fanfic_id = f.id ORDER BY t.tag::text)::text[] AS tags,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', c.id, 'Name', c.name::text, 'Kind', c.kind, 'MediaType', COALESCE(c.media_type, '')
                        ) ORDER BY fc.position)
                 FROM fanfic_categories fc
                 JOIN categories c ON c.id = fc.category_id
                 WHERE fc.fanfic_id = f.id), '[]')::json AS categories,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', ch.id, 'CategoryID', ch.category_id, 'Name', ch.name::text,
                            'IsOriginal', ch.is_original, 'PairingGroup', fc.pairing_group
                        ) ORDER BY fc.position)
                 FROM fanfic_characters fc
                 JOIN characters ch ON ch.id = fc.character_id
                 WHERE fc.fanfic_id = f.id), '[]')::json AS characters,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', ch.id, 'ChapterNum', ch.chapter_number, 'Title', ch.title,
                            'WordCount', ch.word_count, 'CommentCount', ch.comment_count
                        ) ORDER BY ch.chapter_number)
                 FROM fanfic_chapters ch
                 WHERE ch.fanfic_id = f.id), '[]')::json AS chapters
FROM fanfics f
JOIN users u ON f.user_id = u.id
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE f.id = $1;

-- name: GetFanficWhole :one
SELECT f.id, f.user_id, f.title, f.summary, f.notes, f.rating, f.language, f.status, f.is_oneshot,
       f.visibility, f.allow_download, f.cover_image_url, f.cover_thumbnail_url,
       f.word_count, f.view_count, f.comment_count, f.kudos_count, f.bookmark_count,
       f.published_at, f.created_at, f.updated_at,
       u.username AS author_username,
       u.display_name AS author_display_name,
       u.avatar_url AS author_avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       (SELECT COUNT(*) FROM fanfic_chapters ch WHERE ch.fanfic_id = f.id)::bigint AS chapter_count,
       ARRAY(SELECT w.warning FROM fanfic_warnings w WHERE w.fanfic_id = f.id ORDER BY w.warning)::text[] AS warnings,
       ARRAY(SELECT g.genre FROM fanfic_genres g WHERE g.fanfic_id = f.id ORDER BY g.sort_order)::text[] AS genres,
       ARRAY(SELECT t.tag::text FROM fanfic_tags t WHERE t.fanfic_id = f.id ORDER BY t.tag::text)::text[] AS tags,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', c.id, 'Name', c.name::text, 'Kind', c.kind, 'MediaType', COALESCE(c.media_type, '')
                        ) ORDER BY fc.position)
                 FROM fanfic_categories fc
                 JOIN categories c ON c.id = fc.category_id
                 WHERE fc.fanfic_id = f.id), '[]')::json AS categories,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', ch.id, 'CategoryID', ch.category_id, 'Name', ch.name::text,
                            'IsOriginal', ch.is_original, 'PairingGroup', fc.pairing_group
                        ) ORDER BY fc.position)
                 FROM fanfic_characters fc
                 JOIN characters ch ON ch.id = fc.character_id
                 WHERE fc.fanfic_id = f.id), '[]')::json AS characters,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', ch.id, 'FanficID', ch.fanfic_id, 'ChapterNum', ch.chapter_number, 'Title', ch.title,
                            'Body', ch.body, 'WordCount', ch.word_count, 'CommentCount', ch.comment_count,
                            'CreatedAt', to_char(ch.created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
                            'UpdatedAt', to_char(ch.updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
                        ) ORDER BY ch.chapter_number)
                 FROM fanfic_chapters ch
                 WHERE ch.fanfic_id = f.id), '[]')::json AS chapters
FROM fanfics f
JOIN users u ON f.user_id = u.id
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE f.id = $1;

-- name: ListFanfics :many
WITH matching AS (
    SELECT f.id, f.user_id, f.title, f.summary, f.rating, f.language, f.status, f.is_oneshot,
           f.visibility, f.cover_image_url, f.cover_thumbnail_url, f.word_count, f.view_count, f.comment_count,
           f.kudos_count, f.bookmark_count, f.published_at, f.created_at, f.updated_at
    FROM fanfics f
    WHERE (f.status <> 'draft' OR (sqlc.arg(include_own_drafts)::boolean AND f.user_id = sqlc.arg(viewer_id)::uuid))
      AND (sqlc.arg(signed_in)::boolean OR f.visibility = 'public')
      AND (sqlc.narg(author_id)::uuid IS NULL OR f.user_id = sqlc.narg(author_id)::uuid)
      AND (sqlc.arg(search)::text = ''
           OR f.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
           OR f.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text))
      AND (sqlc.narg(category_id)::uuid IS NULL OR EXISTS (
          SELECT 1 FROM fanfic_categories fc WHERE fc.fanfic_id = f.id AND fc.category_id = (
              SELECT COALESCE(c.merged_into, c.id) FROM categories c WHERE c.id = sqlc.narg(category_id)::uuid)))
      AND f.rating = ANY(sqlc.arg(ratings)::text[])
      AND (sqlc.arg(language)::text = '' OR f.language = sqlc.arg(language)::text)
      AND (sqlc.arg(status)::text = '' OR f.status = sqlc.arg(status)::text)
      AND (sqlc.arg(genre_a)::text = '' OR EXISTS (
          SELECT 1 FROM fanfic_genres g WHERE g.fanfic_id = f.id AND g.genre = sqlc.arg(genre_a)::text))
      AND (sqlc.arg(genre_b)::text = '' OR EXISTS (
          SELECT 1 FROM fanfic_genres g WHERE g.fanfic_id = f.id AND g.genre = sqlc.arg(genre_b)::text))
      AND (sqlc.arg(without_genre)::text = '' OR NOT EXISTS (
          SELECT 1 FROM fanfic_genres g WHERE g.fanfic_id = f.id AND g.genre = sqlc.arg(without_genre)::text))
      AND (sqlc.arg(tag)::text = '' OR EXISTS (
          SELECT 1 FROM fanfic_tags t WHERE t.fanfic_id = f.id AND t.tag = sqlc.arg(tag)::citext))
      AND (sqlc.narg(character_a)::uuid IS NULL OR EXISTS (
          SELECT 1 FROM fanfic_characters c WHERE c.fanfic_id = f.id AND c.character_id = sqlc.narg(character_a)::uuid))
      AND (sqlc.narg(character_b)::uuid IS NULL OR EXISTS (
          SELECT 1 FROM fanfic_characters c WHERE c.fanfic_id = f.id AND c.character_id = sqlc.narg(character_b)::uuid))
      AND (sqlc.narg(character_c)::uuid IS NULL OR EXISTS (
          SELECT 1 FROM fanfic_characters c WHERE c.fanfic_id = f.id AND c.character_id = sqlc.narg(character_c)::uuid))
      AND (sqlc.narg(character_d)::uuid IS NULL OR EXISTS (
          SELECT 1 FROM fanfic_characters c WHERE c.fanfic_id = f.id AND c.character_id = sqlc.narg(character_d)::uuid))
      AND (NOT sqlc.arg(pairing)::boolean OR (
          (sqlc.narg(character_a)::uuid IS NULL OR sqlc.narg(character_b)::uuid IS NULL OR EXISTS (
              SELECT 1 FROM fanfic_characters pa
              JOIN fanfic_characters pb ON pb.fanfic_id = pa.fanfic_id AND pb.pairing_group = pa.pairing_group
              WHERE pa.fanfic_id = f.id AND pa.character_id = sqlc.narg(character_a)::uuid AND pb.character_id = sqlc.narg(character_b)::uuid))
          AND (sqlc.narg(character_c)::uuid IS NULL OR sqlc.narg(character_d)::uuid IS NULL OR EXISTS (
              SELECT 1 FROM fanfic_characters pa
              JOIN fanfic_characters pb ON pb.fanfic_id = pa.fanfic_id AND pb.pairing_group = pa.pairing_group
              WHERE pa.fanfic_id = f.id AND pa.character_id = sqlc.narg(character_c)::uuid AND pb.character_id = sqlc.narg(character_d)::uuid))))
      AND (CASE
          WHEN sqlc.arg(without_pairing)::boolean AND sqlc.narg(without_a)::uuid IS NOT NULL AND sqlc.narg(without_b)::uuid IS NOT NULL THEN NOT EXISTS (
              SELECT 1 FROM fanfic_characters pa
              JOIN fanfic_characters pb ON pb.fanfic_id = pa.fanfic_id AND pb.pairing_group = pa.pairing_group
              WHERE pa.fanfic_id = f.id AND pa.character_id = sqlc.narg(without_a)::uuid AND pb.character_id = sqlc.narg(without_b)::uuid)
          ELSE NOT EXISTS (
              SELECT 1 FROM fanfic_characters c
              WHERE c.fanfic_id = f.id AND (c.character_id = sqlc.narg(without_a)::uuid OR c.character_id = sqlc.narg(without_b)::uuid))
      END)
      AND f.word_count >= sqlc.arg(min_words)::int
      AND (sqlc.arg(max_words)::int = 0 OR f.word_count < sqlc.arg(max_words)::int)
      AND (sqlc.narg(updated_since)::timestamptz IS NULL OR f.updated_at >= sqlc.narg(updated_since)::timestamptz)
      AND (sqlc.arg(exclude_user_ids)::text = '' OR f.user_id <> ALL(string_to_array(sqlc.arg(exclude_user_ids)::text, ',')::uuid[]))
      AND (COALESCE(cardinality(sqlc.arg(ids)::uuid[]), 0) = 0 OR f.id = ANY(sqlc.arg(ids)::uuid[]))
),
facets AS (
    SELECT jsonb_build_object(
        'language', (SELECT COALESCE(jsonb_object_agg(x.value, x.n), '{}'::jsonb) FROM (
            SELECT m.language AS value, COUNT(*) AS n FROM matching m GROUP BY m.language) x),
        'rating', (SELECT COALESCE(jsonb_object_agg(x.value, x.n), '{}'::jsonb) FROM (
            SELECT m.rating AS value, COUNT(*) AS n FROM matching m GROUP BY m.rating) x),
        'status', (SELECT COALESCE(jsonb_object_agg(x.value, x.n), '{}'::jsonb) FROM (
            SELECT m.status AS value, COUNT(*) AS n FROM matching m GROUP BY m.status) x),
        'genre', (SELECT COALESCE(jsonb_object_agg(x.value, x.n), '{}'::jsonb) FROM (
            SELECT g.genre AS value, COUNT(*) AS n FROM matching m JOIN fanfic_genres g ON g.fanfic_id = m.id GROUP BY g.genre) x),
        'category', (SELECT COALESCE(jsonb_object_agg(x.value, x.n), '{}'::jsonb) FROM (
            SELECT fc.category_id::text AS value, COUNT(*) AS n FROM matching m JOIN fanfic_categories fc ON fc.fanfic_id = m.id GROUP BY fc.category_id) x),
        'category_names', (SELECT COALESCE(jsonb_object_agg(x.value, x.name), '{}'::jsonb) FROM (
            SELECT DISTINCT c.id::text AS value, c.name::text AS name FROM matching m
            JOIN fanfic_categories fc ON fc.fanfic_id = m.id
            JOIN categories c ON c.id = fc.category_id) x),
        'length', (SELECT jsonb_strip_nulls(jsonb_build_object(
            'under-1k', NULLIF(COUNT(*) FILTER (WHERE m.word_count < 1000), 0),
            'under-5k', NULLIF(COUNT(*) FILTER (WHERE m.word_count < 5000), 0),
            'over-5k', NULLIF(COUNT(*) FILTER (WHERE m.word_count > 5000), 0),
            'over-10k', NULLIF(COUNT(*) FILTER (WHERE m.word_count > 10000), 0),
            'over-30k', NULLIF(COUNT(*) FILTER (WHERE m.word_count > 30000), 0),
            'over-50k', NULLIF(COUNT(*) FILTER (WHERE m.word_count > 50000), 0),
            'over-100k', NULLIF(COUNT(*) FILTER (WHERE m.word_count > 100000), 0)
        )) FROM matching m)
    ) AS counts
)
SELECT m.id, m.user_id, m.title, m.summary, m.rating, m.language, m.status, m.is_oneshot,
       m.visibility, m.cover_image_url, m.cover_thumbnail_url, m.word_count, m.view_count, m.comment_count,
       m.kudos_count, m.bookmark_count, m.published_at, m.created_at, m.updated_at,
       u.username AS author_username,
       u.display_name AS author_display_name,
       u.avatar_url AS author_avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       (SELECT COUNT(*) FROM fanfic_chapters ch WHERE ch.fanfic_id = m.id)::bigint AS chapter_count,
       COUNT(*) OVER ()::bigint AS total,
       (CASE WHEN sqlc.arg(with_facets)::boolean THEN (SELECT counts FROM facets) ELSE '{}'::jsonb END)::jsonb AS facets
FROM matching m
JOIN users u ON u.id = m.user_id
LEFT JOIN user_roles r ON r.user_id = u.id
ORDER BY
    CASE WHEN sqlc.arg(sort)::text = 'relevance' THEN array_position(sqlc.arg(ids)::uuid[], m.id) END,
    CASE WHEN sqlc.arg(sort)::text = 'published' THEN m.published_at END DESC NULLS LAST,
    CASE WHEN sqlc.arg(sort)::text = 'hits' THEN m.view_count END DESC,
    CASE WHEN sqlc.arg(sort)::text = 'words' THEN m.word_count END DESC,
    m.updated_at DESC,
    m.id
LIMIT sqlc.arg(row_limit)::int OFFSET sqlc.arg(row_offset)::int;

-- name: UpdateFanficAsOwner :one
UPDATE fanfics
SET title = sqlc.arg(title), summary = sqlc.arg(summary), notes = sqlc.arg(notes), rating = sqlc.arg(rating),
    language = sqlc.arg(language), status = sqlc.arg(status), is_oneshot = sqlc.arg(is_oneshot),
    visibility = sqlc.arg(visibility), allow_download = sqlc.arg(allow_download), updated_at = NOW(),
    published_at = COALESCE(published_at, CASE WHEN sqlc.arg(status)::text <> 'draft' THEN NOW() END)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING (published_at IS NOT DISTINCT FROM NOW())::boolean AS first_published;

-- name: UpdateFanficAsAdmin :one
UPDATE fanfics
SET title = sqlc.arg(title), summary = sqlc.arg(summary), notes = sqlc.arg(notes), rating = sqlc.arg(rating),
    language = sqlc.arg(language), status = sqlc.arg(status), is_oneshot = sqlc.arg(is_oneshot),
    visibility = sqlc.arg(visibility), allow_download = sqlc.arg(allow_download), updated_at = NOW(),
    published_at = COALESCE(published_at, CASE WHEN sqlc.arg(status)::text <> 'draft' THEN NOW() END)
WHERE id = sqlc.arg(id)
RETURNING (published_at IS NOT DISTINCT FROM NOW())::boolean AS first_published;

-- name: UpdateFanficCoverImage :exec
UPDATE fanfics SET cover_image_url = $1, cover_thumbnail_url = $2 WHERE id = $3;

-- name: GetFanficCoverPaths :one
SELECT cover_image_url, cover_thumbnail_url FROM fanfics WHERE id = $1;

-- name: UpdateFanficWordCount :exec
UPDATE fanfics
SET word_count = COALESCE((SELECT SUM(ch.word_count) FROM fanfic_chapters ch WHERE ch.fanfic_id = $1), 0), updated_at = NOW()
WHERE id = $1;

-- name: CreateFanficChapter :one
INSERT INTO fanfic_chapters (fanfic_id, chapter_number, title, body, word_count)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, fanfic_id, chapter_number, title, body, word_count, created_at, updated_at, comment_count;

-- name: UpdateFanficChapter :exec
UPDATE fanfic_chapters SET title = $1, body = $2, word_count = $3, updated_at = NOW() WHERE id = $4;

-- name: DeleteFanficChapter :one
DELETE FROM fanfic_chapters WHERE id = $1 RETURNING fanfic_id, chapter_number;

-- name: RenumberFanficChaptersAfter :exec
UPDATE fanfic_chapters SET chapter_number = chapter_number - 1
WHERE fanfic_id = $1 AND chapter_number > $2;

-- name: GetFanficChapter :one
SELECT f.user_id, f.status, f.visibility,
       (SELECT COUNT(*) FROM fanfic_chapters c WHERE c.fanfic_id = f.id)::bigint AS chapter_count,
       ch.id, ch.fanfic_id, ch.chapter_number, ch.title, ch.body, ch.word_count, ch.created_at, ch.updated_at
FROM fanfics f
LEFT JOIN fanfic_chapters ch ON ch.fanfic_id = f.id AND ch.chapter_number = sqlc.arg(chapter_number)
WHERE f.id = sqlc.arg(fanfic_id);

-- name: GetNextFanficChapterNumber :one
SELECT (COALESCE(MAX(chapter_number), 0) + 1)::int AS next_number FROM fanfic_chapters WHERE fanfic_id = $1;

-- name: GetFanficChapterRef :one
SELECT ch.fanfic_id, ch.chapter_number, f.title, f.user_id, f.status, f.visibility
FROM fanfic_chapters ch
JOIN fanfics f ON f.id = ch.fanfic_id
WHERE ch.id = $1;

-- name: AddFanficGenre :exec
INSERT INTO fanfic_genres (fanfic_id, genre, sort_order) VALUES ($1, $2, $3);

-- name: DeleteFanficGenres :exec
DELETE FROM fanfic_genres WHERE fanfic_id = $1;

-- name: GetFanficGenresBatch :many
SELECT fanfic_id, genre FROM fanfic_genres
WHERE fanfic_id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY sort_order ASC;

-- name: AddFanficTag :exec
INSERT INTO fanfic_tags (fanfic_id, tag) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: DeleteFanficTags :exec
DELETE FROM fanfic_tags WHERE fanfic_id = $1;

-- name: GetFanficTagsBatch :many
SELECT fanfic_id, tag::text AS tag FROM fanfic_tags
WHERE fanfic_id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY tag ASC;

-- name: AddFanficWarning :exec
INSERT INTO fanfic_warnings (fanfic_id, warning) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: DeleteFanficWarnings :exec
DELETE FROM fanfic_warnings WHERE fanfic_id = $1;

-- name: GetFanficWarningsBatch :many
SELECT fanfic_id, warning FROM fanfic_warnings
WHERE fanfic_id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY warning ASC;

-- name: AddFanficCategory :exec
INSERT INTO fanfic_categories (fanfic_id, category_id, position) VALUES ($1, $2, $3);

-- name: DeleteFanficCategories :exec
DELETE FROM fanfic_categories WHERE fanfic_id = $1;

-- name: GetFanficCategoriesBatch :many
SELECT fc.fanfic_id, c.id, c.kind, c.name::text AS name, COALESCE(c.media_type, '')::text AS media_type
FROM fanfic_categories fc
JOIN categories c ON c.id = fc.category_id
WHERE fc.fanfic_id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY fc.position ASC;

-- name: AddFanficCharacter :exec
INSERT INTO fanfic_characters (fanfic_id, character_id, position, pairing_group) VALUES ($1, $2, $3, $4);

-- name: DeleteFanficCharacters :exec
DELETE FROM fanfic_characters WHERE fanfic_id = $1;

-- name: GetFanficCharactersBatch :many
SELECT fc.fanfic_id, ch.id, ch.category_id, ch.name::text AS name, ch.is_original, fc.pairing_group
FROM fanfic_characters fc
JOIN characters ch ON ch.id = fc.character_id
WHERE fc.fanfic_id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY fc.position ASC;

-- name: ListLanguages :many
SELECT code, name FROM languages ORDER BY name ASC;

-- name: ListGenres :many
SELECT name FROM genres ORDER BY lower(name) ASC;

-- name: CreateGenre :exec
INSERT INTO genres (name) VALUES ($1);

-- name: GetFanficReadingProgress :one
SELECT chapter_number FROM fanfic_reading_progress WHERE user_id = $1 AND fanfic_id = $2;

-- name: ListFanficReadingProgress :many
SELECT fanfic_id, chapter_number, updated_at FROM fanfic_reading_progress
WHERE user_id = $1
ORDER BY updated_at DESC
LIMIT sqlc.arg(row_limit);

-- name: SetFanficReadingProgress :exec
INSERT INTO fanfic_reading_progress (user_id, fanfic_id, chapter_number, updated_at)
VALUES ($1, $2, $3, NOW())
ON CONFLICT (user_id, fanfic_id) DO UPDATE SET chapter_number = $3, updated_at = NOW();

-- name: DeleteFanficViewsBefore :execrows
DELETE FROM fanfic_views WHERE viewed_at < $1;

-- name: CountSitemapFanfics :one
SELECT COUNT(*) FROM fanfics
WHERE status <> 'draft' AND visibility = 'public';

-- name: ListSitemapFanfics :many
SELECT id, updated_at FROM fanfics
WHERE status <> 'draft' AND visibility = 'public'
ORDER BY created_at, id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: ListFanficIDsByAuthor :many
SELECT id FROM fanfics WHERE user_id = $1 ORDER BY created_at, id;

-- name: AppendFanficCharacter :execrows
INSERT INTO fanfic_characters (fanfic_id, character_id, position, pairing_group)
SELECT sqlc.arg(fanfic_id)::uuid, sqlc.arg(character_id)::uuid, COALESCE(MAX(fc.position) + 1, 0), sqlc.narg(pairing_group)::smallint
FROM fanfic_characters fc
WHERE fc.fanfic_id = sqlc.arg(fanfic_id)::uuid
HAVING COALESCE(MAX(fc.position) + 1, 0) <= 3
ON CONFLICT DO NOTHING;

-- name: RepointFanficCategories :exec
UPDATE fanfic_categories fc SET category_id = sqlc.arg(target_id)
WHERE fc.category_id = sqlc.arg(source_id)
  AND NOT EXISTS (SELECT 1 FROM fanfic_categories x WHERE x.fanfic_id = fc.fanfic_id AND x.category_id = sqlc.arg(target_id));

-- name: DeleteFanficCategoriesFor :exec
DELETE FROM fanfic_categories WHERE category_id = $1;

-- name: RepointFanficCharacters :exec
UPDATE fanfic_characters fc SET character_id = sqlc.arg(target_id)
WHERE fc.character_id = sqlc.arg(source_id)
  AND NOT EXISTS (SELECT 1 FROM fanfic_characters x WHERE x.fanfic_id = fc.fanfic_id AND x.character_id = sqlc.arg(target_id));

-- name: DeleteFanficCharactersFor :exec
DELETE FROM fanfic_characters WHERE character_id = $1;

-- name: ListStoriesInCategory :many
SELECT f.id, f.user_id, f.title
FROM fanfic_categories fc
JOIN fanfics f ON f.id = fc.fanfic_id
WHERE fc.category_id = $1;

-- name: ListStoriesWithCharacter :many
SELECT f.id, f.user_id, f.title
FROM fanfic_characters fc
JOIN fanfics f ON f.id = fc.fanfic_id
WHERE fc.character_id = $1;
