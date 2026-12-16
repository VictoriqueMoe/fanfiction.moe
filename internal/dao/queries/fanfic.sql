-- name: CreateFanfic :one
INSERT INTO fanfics (user_id, title, summary, notes, rating, language, status, is_oneshot, visibility, allow_download,
                     anonymous, cover_caption, published_at, profile_position)
VALUES (sqlc.arg(user_id), sqlc.arg(title), sqlc.arg(summary), sqlc.arg(notes), sqlc.arg(rating), sqlc.arg(language),
        sqlc.arg(status), sqlc.arg(is_oneshot), sqlc.arg(visibility), sqlc.arg(allow_download), sqlc.arg(anonymous),
        sqlc.arg(cover_caption),
        CASE WHEN sqlc.arg(status)::text = 'draft' THEN NULL ELSE NOW() END,
        (SELECT COALESCE(MAX(own.profile_position), 0) + 1 FROM fanfics own WHERE own.user_id = sqlc.arg(user_id)))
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
       f.visibility, f.allow_download, f.anonymous, f.cover_image_url, f.cover_thumbnail_url, f.cover_caption,
       f.word_count, f.view_count, f.comment_count, f.kudos_count, f.bookmark_count,
       f.published_at, f.created_at, f.updated_at, f.edited_at,
       u.username AS author_username,
       u.display_name AS author_display_name,
       u.avatar_url AS author_avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       u.allow_kudos AS author_allow_kudos,
       (SELECT COUNT(*) FROM fanfic_chapters ch WHERE ch.fanfic_id = f.id)::bigint AS chapter_count,
       ARRAY(SELECT w.warning FROM fanfic_warnings w WHERE w.fanfic_id = f.id ORDER BY w.warning)::text[] AS warnings,
       ARRAY(SELECT g.genre FROM fanfic_genres g WHERE g.fanfic_id = f.id ORDER BY g.sort_order)::text[] AS genres,
       ARRAY(SELECT tg.name::text FROM fanfic_tags t JOIN tags tg ON tg.id = t.tag_id WHERE t.fanfic_id = f.id ORDER BY t.sort_order, tg.name::text)::text[] AS tags,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', c.id, 'Name', c.name::text, 'Kind', c.kind, 'MediaType', COALESCE(c.media_type, '')
                        ) ORDER BY fc.position)
                 FROM fanfic_categories fc
                 JOIN categories c ON c.id = fc.category_id
                 WHERE fc.fanfic_id = f.id), '[]')::json AS categories,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', ch.id, 'CategoryID', ch.category_id, 'Name', ch.name::text,
                            'IsOriginal', ch.is_original, 'FanMade', ch.fan_made
                        ) ORDER BY fc.position)
                 FROM fanfic_characters fc
                 JOIN characters ch ON ch.id = fc.character_id
                 WHERE fc.fanfic_id = f.id), '[]')::json AS characters,
       COALESCE((SELECT json_agg(json_build_object(
                            'Kind', p.kind, 'Side', p.side,
                            'CharacterIDs', (SELECT COALESCE(json_agg(pc.character_id ORDER BY fc.position), '[]')
                                             FROM fanfic_pairing_characters pc
                                             JOIN fanfic_characters fc ON fc.fanfic_id = pc.fanfic_id AND fc.character_id = pc.character_id
                                             WHERE pc.fanfic_id = p.fanfic_id AND pc.position = p.position)
                        ) ORDER BY p.position)
                 FROM fanfic_pairings p
                 WHERE p.fanfic_id = f.id), '[]')::json AS pairings,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', ch.id, 'ChapterNum', ch.chapter_number, 'Title', ch.title,
                            'WordCount', ch.word_count, 'CommentCount', ch.comment_count,
                            'WaitingPictures', ch.waiting_pictures
                        ) ORDER BY ch.chapter_number)
                 FROM fanfic_chapters ch
                 WHERE ch.fanfic_id = f.id), '[]')::json AS chapters
FROM fanfics f
JOIN users u ON f.user_id = u.id
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE f.id = $1;

-- name: GetFanficWhole :one
SELECT f.id, f.user_id, f.title, f.summary, f.notes, f.rating, f.language, f.status, f.is_oneshot,
       f.visibility, f.allow_download, f.anonymous, f.cover_image_url, f.cover_thumbnail_url, f.cover_caption,
       f.word_count, f.view_count, f.comment_count, f.kudos_count, f.bookmark_count,
       f.published_at, f.created_at, f.updated_at, f.edited_at,
       u.username AS author_username,
       u.display_name AS author_display_name,
       u.avatar_url AS author_avatar_url,
       COALESCE(r.role, '')::text AS author_role,
       u.allow_kudos AS author_allow_kudos,
       (SELECT COUNT(*) FROM fanfic_chapters ch WHERE ch.fanfic_id = f.id)::bigint AS chapter_count,
       ARRAY(SELECT w.warning FROM fanfic_warnings w WHERE w.fanfic_id = f.id ORDER BY w.warning)::text[] AS warnings,
       ARRAY(SELECT g.genre FROM fanfic_genres g WHERE g.fanfic_id = f.id ORDER BY g.sort_order)::text[] AS genres,
       ARRAY(SELECT tg.name::text FROM fanfic_tags t JOIN tags tg ON tg.id = t.tag_id WHERE t.fanfic_id = f.id ORDER BY t.sort_order, tg.name::text)::text[] AS tags,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', c.id, 'Name', c.name::text, 'Kind', c.kind, 'MediaType', COALESCE(c.media_type, '')
                        ) ORDER BY fc.position)
                 FROM fanfic_categories fc
                 JOIN categories c ON c.id = fc.category_id
                 WHERE fc.fanfic_id = f.id), '[]')::json AS categories,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', ch.id, 'CategoryID', ch.category_id, 'Name', ch.name::text,
                            'IsOriginal', ch.is_original, 'FanMade', ch.fan_made
                        ) ORDER BY fc.position)
                 FROM fanfic_characters fc
                 JOIN characters ch ON ch.id = fc.character_id
                 WHERE fc.fanfic_id = f.id), '[]')::json AS characters,
       COALESCE((SELECT json_agg(json_build_object(
                            'Kind', p.kind, 'Side', p.side,
                            'CharacterIDs', (SELECT COALESCE(json_agg(pc.character_id ORDER BY fc.position), '[]')
                                             FROM fanfic_pairing_characters pc
                                             JOIN fanfic_characters fc ON fc.fanfic_id = pc.fanfic_id AND fc.character_id = pc.character_id
                                             WHERE pc.fanfic_id = p.fanfic_id AND pc.position = p.position)
                        ) ORDER BY p.position)
                 FROM fanfic_pairings p
                 WHERE p.fanfic_id = f.id), '[]')::json AS pairings,
       COALESCE((SELECT json_agg(json_build_object(
                            'ID', ch.id, 'FanficID', ch.fanfic_id, 'ChapterNum', ch.chapter_number, 'Title', ch.title,
                            'Body', ch.body, 'WordCount', ch.word_count, 'CommentCount', ch.comment_count,
                            'NotesBefore', ch.notes_before, 'NotesAfter', ch.notes_after,
                            'CreatedAt', to_char(ch.created_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'),
                            'UpdatedAt', to_char(ch.updated_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"')
                        ) ORDER BY ch.chapter_number)
                 FROM fanfic_chapters ch
                 WHERE ch.fanfic_id = f.id), '[]')::json AS chapters
FROM fanfics f
JOIN users u ON f.user_id = u.id
LEFT JOIN user_roles r ON r.user_id = u.id
WHERE f.id = $1;

-- name: CurrentCategoryID :one
SELECT COALESCE(c.merged_into, c.id)::uuid FROM categories c WHERE c.id = $1;

-- name: UpdateFanficAsOwner :one
UPDATE fanfics
SET title = sqlc.arg(title), summary = sqlc.arg(summary), notes = sqlc.arg(notes), rating = sqlc.arg(rating),
    language = sqlc.arg(language), status = sqlc.arg(status), is_oneshot = sqlc.arg(is_oneshot),
    visibility = sqlc.arg(visibility), allow_download = sqlc.arg(allow_download), anonymous = sqlc.arg(anonymous),
    cover_caption = sqlc.arg(cover_caption), edited_at = NOW(),
    updated_at = CASE
        WHEN sqlc.arg(status)::text <> 'draft'
            AND (published_at IS NULL OR (visibility = 'unlisted' AND sqlc.arg(visibility)::text <> 'unlisted'))
            THEN NOW()
        ELSE updated_at
    END,
    published_at = COALESCE(published_at, CASE WHEN sqlc.arg(status)::text <> 'draft' THEN NOW() END)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING (published_at IS NOT DISTINCT FROM NOW())::boolean AS first_published,
          (updated_at IS NOT DISTINCT FROM NOW())::boolean AS returned;

-- name: UpdateFanficAsAdmin :one
UPDATE fanfics
SET title = sqlc.arg(title), summary = sqlc.arg(summary), notes = sqlc.arg(notes), rating = sqlc.arg(rating),
    language = sqlc.arg(language), status = sqlc.arg(status), is_oneshot = sqlc.arg(is_oneshot),
    visibility = sqlc.arg(visibility), allow_download = sqlc.arg(allow_download), anonymous = sqlc.arg(anonymous),
    cover_caption = sqlc.arg(cover_caption), edited_at = NOW(),
    updated_at = CASE
        WHEN sqlc.arg(status)::text <> 'draft'
            AND (published_at IS NULL OR (visibility = 'unlisted' AND sqlc.arg(visibility)::text <> 'unlisted'))
            THEN NOW()
        ELSE updated_at
    END,
    published_at = COALESCE(published_at, CASE WHEN sqlc.arg(status)::text <> 'draft' THEN NOW() END)
WHERE id = sqlc.arg(id)
RETURNING (published_at IS NOT DISTINCT FROM NOW())::boolean AS first_published,
          (updated_at IS NOT DISTINCT FROM NOW())::boolean AS returned;

-- name: UpdateFanficCoverImage :exec
UPDATE fanfics SET cover_image_url = $1, cover_thumbnail_url = $2, edited_at = NOW() WHERE id = $3;

-- name: GetFanficCoverPaths :one
SELECT cover_image_url, cover_thumbnail_url FROM fanfics WHERE id = $1;

-- name: UpdateFanficWordCount :exec
UPDATE fanfics
SET word_count = COALESCE((SELECT SUM(ch.word_count) FROM fanfic_chapters ch WHERE ch.fanfic_id = $1), 0), edited_at = NOW()
WHERE id = $1;

-- name: TouchFanfic :exec
UPDATE fanfics SET updated_at = NOW() WHERE id = $1;

-- name: LockProfileOrder :exec
SELECT u.id FROM users u WHERE u.id = $1 FOR NO KEY UPDATE;

-- name: LockFanficsOfAuthor :exec
SELECT f.id FROM fanfics f
WHERE f.user_id = $1
ORDER BY f.id
FOR NO KEY UPDATE;

-- name: GetProfilePositionAt :one
SELECT profile_position FROM fanfics
WHERE user_id = sqlc.arg(user_id)
ORDER BY profile_position DESC
LIMIT 1 OFFSET sqlc.arg(skip);

-- name: GetLowestProfilePosition :one
SELECT profile_position FROM fanfics
WHERE user_id = $1
ORDER BY profile_position
LIMIT 1;

-- name: MoveFanficOnProfile :execrows
UPDATE fanfics f
SET profile_position = CASE
    WHEN f.id = sqlc.arg(id) THEN sqlc.arg(position)::int
    WHEN moving.profile_position < sqlc.arg(position)::int THEN f.profile_position - 1
    ELSE f.profile_position + 1
END
FROM (SELECT own.user_id, own.profile_position FROM fanfics own WHERE own.id = sqlc.arg(id)) moving
WHERE f.user_id = moving.user_id
  AND f.profile_position BETWEEN LEAST(moving.profile_position, sqlc.arg(position)::int)
                             AND GREATEST(moving.profile_position, sqlc.arg(position)::int);

-- name: CreateFanficChapter :one
INSERT INTO fanfic_chapters (fanfic_id, chapter_number, title, body, word_count, notes_before, notes_after, waiting_pictures)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING id, fanfic_id, chapter_number, title, body, word_count, created_at, updated_at, comment_count, notes_before, notes_after, waiting_pictures;

-- name: UpdateFanficChapter :exec
UPDATE fanfic_chapters SET title = $1, body = $2, word_count = $3, notes_before = $4, notes_after = $5, waiting_pictures = $6, updated_at = NOW() WHERE id = $7;

-- name: DeleteFanficChapter :one
DELETE FROM fanfic_chapters WHERE id = $1 RETURNING fanfic_id, chapter_number;

-- name: RenumberFanficChaptersAfter :exec
UPDATE fanfic_chapters SET chapter_number = chapter_number - 1
WHERE fanfic_id = $1 AND chapter_number > $2;

-- name: GetFanficChapter :one
SELECT f.user_id, f.status, f.visibility,
       (SELECT COUNT(*) FROM fanfic_chapters c WHERE c.fanfic_id = f.id)::bigint AS chapter_count,
       ch.id, ch.fanfic_id, ch.chapter_number, ch.title, ch.body, ch.word_count, ch.created_at, ch.updated_at,
       ch.notes_before, ch.notes_after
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

-- name: AddFanficUnusedImage :exec
INSERT INTO fanfic_unused_images (url, user_id) VALUES ($1, $2);

-- name: SetFanficChapterImages :many
WITH wanted AS (
    SELECT DISTINCT unnest(COALESCE(sqlc.arg(urls)::text[], '{}'::text[])) AS url
), dropped AS (
    DELETE FROM fanfic_chapter_images ci
    WHERE ci.chapter_id = sqlc.arg(chapter_id)::uuid AND ci.url NOT IN (SELECT wanted.url FROM wanted)
    RETURNING ci.url
), placed AS (
    INSERT INTO fanfic_chapter_images (chapter_id, url)
    SELECT sqlc.arg(chapter_id)::uuid, wanted.url FROM wanted
    ON CONFLICT DO NOTHING
), claimed AS (
    DELETE FROM fanfic_unused_images ui
    WHERE ui.user_id = ANY(sqlc.arg(owner_ids)::uuid[]) AND ui.url IN (SELECT wanted.url FROM wanted)
)
SELECT dropped.url
FROM dropped
WHERE NOT EXISTS (
    SELECT 1 FROM fanfic_chapter_images other
    WHERE other.url = dropped.url AND other.chapter_id <> sqlc.arg(chapter_id)::uuid
);

-- name: ExpireFanficUnusedImages :many
WITH expired AS (
    DELETE FROM fanfic_unused_images ui
    WHERE ui.created_at < sqlc.arg(cutoff)::timestamptz
    RETURNING ui.url
)
SELECT expired.url
FROM expired
WHERE NOT EXISTS (SELECT 1 FROM fanfic_chapter_images ci WHERE ci.url = expired.url);

-- name: ListFanficImagesOnlyIn :many
SELECT DISTINCT ci.url
FROM fanfic_chapter_images ci
JOIN fanfic_chapters ch ON ch.id = ci.chapter_id
WHERE ch.fanfic_id = sqlc.arg(fanfic_id)::uuid
  AND NOT EXISTS (
      SELECT 1 FROM fanfic_chapter_images other
      JOIN fanfic_chapters other_chapter ON other_chapter.id = other.chapter_id
      WHERE other.url = ci.url AND other_chapter.fanfic_id <> sqlc.arg(fanfic_id)::uuid
  );

-- name: ListChapterImagesOnlyIn :many
SELECT ci.url
FROM fanfic_chapter_images ci
WHERE ci.chapter_id = sqlc.arg(chapter_id)::uuid
  AND NOT EXISTS (
      SELECT 1 FROM fanfic_chapter_images other
      WHERE other.url = ci.url AND other.chapter_id <> sqlc.arg(chapter_id)::uuid
  );

-- name: ListOwnedFanficImages :many
SELECT ui.url
FROM fanfic_unused_images ui
WHERE ui.user_id = ANY(sqlc.arg(owner_ids)::uuid[]) AND ui.url = ANY(sqlc.arg(urls)::text[])
UNION
SELECT ci.url
FROM fanfic_chapter_images ci
JOIN fanfic_chapters ch ON ch.id = ci.chapter_id
JOIN fanfics f ON f.id = ch.fanfic_id
WHERE f.user_id = ANY(sqlc.arg(owner_ids)::uuid[]) AND ci.url = ANY(sqlc.arg(urls)::text[]);

-- name: ListFanficImageUses :many
SELECT f.user_id, f.status, f.visibility, false AS unused
FROM fanfic_chapter_images ci
JOIN fanfic_chapters ch ON ch.id = ci.chapter_id
JOIN fanfics f ON f.id = ch.fanfic_id
WHERE ci.url = sqlc.arg(url)::text
UNION ALL
SELECT ui.user_id, ''::text, ''::text, true
FROM fanfic_unused_images ui
WHERE ui.url = sqlc.arg(url)::text;

-- name: AddFanficGenre :exec
INSERT INTO fanfic_genres (fanfic_id, genre, sort_order) VALUES ($1, $2, $3);

-- name: DeleteFanficGenres :exec
DELETE FROM fanfic_genres WHERE fanfic_id = $1;

-- name: GetFanficGenresBatch :many
SELECT fanfic_id, genre FROM fanfic_genres
WHERE fanfic_id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY sort_order ASC;

-- name: LockTags :exec
INSERT INTO tags AS t (name)
SELECT wanted.name
FROM (
    SELECT DISTINCT ON (n::citext) n AS name
    FROM unnest(sqlc.arg(names)::text[]) AS n
    WHERE btrim(n) <> ''
    ORDER BY n::citext
) wanted
ORDER BY wanted.name::citext
ON CONFLICT (name) DO UPDATE SET name = t.name;

-- name: LockTagsOfFanfics :exec
SELECT t.id FROM tags t
WHERE t.id IN (SELECT ft.tag_id FROM fanfic_tags ft WHERE ft.fanfic_id = ANY(sqlc.arg(fanfic_ids)::uuid[]))
ORDER BY t.name
FOR NO KEY UPDATE;

-- name: LockFanficChaptersForCounting :exec
SELECT ch.id FROM fanfic_chapters ch
WHERE ch.fanfic_id = ANY(sqlc.arg(fanfic_ids)::uuid[])
   OR ch.id IN (SELECT cc.chapter_id FROM fanfic_chapter_comments cc WHERE cc.user_id = sqlc.arg(reacted_by))
ORDER BY ch.id
FOR UPDATE;

-- name: LockFanficsForCounting :exec
SELECT f.id FROM fanfics f
WHERE f.id = ANY(sqlc.arg(fanfic_ids)::uuid[])
   OR f.id IN (SELECT k.fanfic_id FROM kudos k WHERE k.user_id = sqlc.arg(reacted_by))
   OR f.id IN (SELECT b.fanfic_id FROM bookmarks b WHERE b.user_id = sqlc.arg(reacted_by))
   OR f.id IN (SELECT c.fanfic_id FROM fanfic_comments c WHERE c.user_id = sqlc.arg(reacted_by))
   OR f.id IN (SELECT cc.fanfic_id FROM fanfic_chapter_comments cc WHERE cc.user_id = sqlc.arg(reacted_by))
ORDER BY f.id
FOR UPDATE;

-- name: LockFanficsForViews :exec
SELECT f.id FROM fanfics f
WHERE f.id = ANY(sqlc.arg(fanfic_ids)::uuid[])
ORDER BY f.id
FOR NO KEY UPDATE;

-- name: AddFanficViewCounts :exec
UPDATE fanfics f
SET view_count = f.view_count + added.views
FROM (SELECT unnest(sqlc.arg(fanfic_ids)::uuid[]) AS id, unnest(sqlc.arg(views)::int[]) AS views) added
WHERE f.id = added.id;

-- name: RemoveFanficTags :exec
DELETE FROM fanfic_tags ft
USING tags tg
WHERE ft.fanfic_id = sqlc.arg(fanfic_id) AND tg.id = ft.tag_id
  AND NOT (tg.name = ANY(sqlc.arg(names)::citext[]));

-- name: AddFanficTags :exec
WITH missing AS (
    SELECT DISTINCT ON (n::citext) n AS name, (position - 1)::smallint AS sort_order
    FROM unnest(sqlc.arg(names)::text[]) WITH ORDINALITY AS wanted(n, position)
    WHERE btrim(n) <> ''
      AND NOT EXISTS (SELECT 1 FROM fanfic_tags ft JOIN tags tg ON tg.id = ft.tag_id
                      WHERE ft.fanfic_id = sqlc.arg(fanfic_id) AND tg.name = n::citext)
    ORDER BY n::citext, position
), saved AS (
    INSERT INTO tags AS t (name)
    SELECT missing.name FROM missing ORDER BY missing.name::citext
    ON CONFLICT (name) DO UPDATE SET name = t.name
    RETURNING t.id, t.name
)
INSERT INTO fanfic_tags (fanfic_id, tag_id, sort_order)
SELECT sqlc.arg(fanfic_id), saved.id, missing.sort_order
FROM saved
JOIN missing ON missing.name::citext = saved.name
ON CONFLICT DO NOTHING;

-- name: OrderFanficTags :exec
UPDATE fanfic_tags ft
SET sort_order = wanted.sort_order
FROM (
    SELECT DISTINCT ON (n::citext) n::citext AS name, (position - 1)::smallint AS sort_order
    FROM unnest(sqlc.arg(names)::text[]) WITH ORDINALITY AS listed(n, position)
    ORDER BY n::citext, position
) wanted
JOIN tags tg ON tg.name = wanted.name
WHERE ft.fanfic_id = sqlc.arg(fanfic_id) AND ft.tag_id = tg.id AND ft.sort_order <> wanted.sort_order;

-- name: GetFanficTagsBatch :many
SELECT ft.fanfic_id, tg.name::text AS tag
FROM fanfic_tags ft
JOIN tags tg ON tg.id = ft.tag_id
WHERE ft.fanfic_id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY ft.sort_order, tg.name;

-- name: GetFanficCountState :one
SELECT f.user_id, f.status, f.rating, f.visibility,
       ARRAY(SELECT tg.name::text FROM fanfic_tags ft JOIN tags tg ON tg.id = ft.tag_id WHERE ft.fanfic_id = f.id)::text[] AS tags,
       ARRAY(SELECT fc.category_id FROM fanfic_categories fc WHERE fc.fanfic_id = f.id ORDER BY fc.position)::uuid[] AS category_ids
FROM fanfics f
WHERE f.id = $1;

-- name: ListFanficCategoryIDs :many
SELECT category_id FROM fanfic_categories WHERE fanfic_id = $1 ORDER BY position;

-- name: RefreshFanficCatalogueScopes :exec
UPDATE fanfics
SET catalogue_scopes = story_scopes(id)
WHERE id = $1 AND catalogue_scopes IS DISTINCT FROM story_scopes(id);

-- name: SuggestFanficTags :many
SELECT t.name::text AS tag, seen.shown::bigint AS story_count, seen.hidden::bigint AS hidden_count
FROM tags t
CROSS JOIN LATERAL tag_stories(t.id, sqlc.arg(reader)::uuid, sqlc.arg(hides_mature)::boolean, sqlc.arg(languages)::text[], sqlc.arg(blocked)::uuid[]) seen
WHERE (t.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR t.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text))
  AND seen.shown + seen.hidden > 0
ORDER BY story_count DESC, hidden_count DESC, t.name
LIMIT sqlc.arg(row_limit);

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
INSERT INTO fanfic_characters (fanfic_id, character_id, position) VALUES ($1, $2, $3);

-- name: DeleteFanficCharacters :exec
DELETE FROM fanfic_characters WHERE fanfic_id = $1;

-- name: AddFanficPairing :exec
INSERT INTO fanfic_pairings (fanfic_id, position, kind, side) VALUES ($1, $2, $3, $4);

-- name: AddFanficPairingCharacter :exec
INSERT INTO fanfic_pairing_characters (fanfic_id, position, character_id) VALUES ($1, $2, $3);

-- name: DeleteFanficPairings :exec
DELETE FROM fanfic_pairings WHERE fanfic_id = $1;

-- name: GetFanficCharactersBatch :many
SELECT fc.fanfic_id, ch.id, ch.category_id, ch.name::text AS name, ch.is_original, ch.fan_made
FROM fanfic_characters fc
JOIN characters ch ON ch.id = fc.character_id
WHERE fc.fanfic_id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY fc.position ASC;

-- name: GetFanficPairingsBatch :many
SELECT p.fanfic_id, p.position, p.kind, p.side, pc.character_id
FROM fanfic_pairings p
JOIN fanfic_pairing_characters pc ON pc.fanfic_id = p.fanfic_id AND pc.position = p.position
JOIN fanfic_characters fc ON fc.fanfic_id = pc.fanfic_id AND fc.character_id = pc.character_id
WHERE p.fanfic_id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY p.fanfic_id, p.position, fc.position;

-- name: ListLanguages :many
SELECT code, name FROM languages ORDER BY name ASC;

-- name: ListGenres :many
SELECT name FROM genres ORDER BY lower(name) ASC;

-- name: CreateGenre :exec
INSERT INTO genres (name) VALUES ($1);

-- name: GetFanficReadingProgress :one
SELECT chapter_number, read_through, updated_at FROM fanfic_reading_progress WHERE user_id = $1 AND fanfic_id = $2;

-- name: ListFanficReadingProgress :many
SELECT rp.fanfic_id, rp.chapter_number, rp.read_through, rp.updated_at FROM fanfic_reading_progress rp
WHERE rp.user_id = $1
  AND rp.read_through < GREATEST(1, (SELECT COUNT(*) FROM fanfic_chapters ch WHERE ch.fanfic_id = rp.fanfic_id))
ORDER BY rp.updated_at DESC
LIMIT sqlc.arg(row_limit);

-- name: SetFanficReadingProgress :one
INSERT INTO fanfic_reading_progress (user_id, fanfic_id, chapter_number, read_through, updated_at)
VALUES (sqlc.arg(user_id), sqlc.arg(fanfic_id), sqlc.arg(chapter_number), sqlc.arg(chapter_number)::int - 1, NOW())
ON CONFLICT (user_id, fanfic_id) DO UPDATE SET
    chapter_number = EXCLUDED.chapter_number,
    read_through = GREATEST(fanfic_reading_progress.read_through, EXCLUDED.read_through),
    updated_at = NOW()
RETURNING chapter_number, read_through, updated_at;

-- name: MarkFanficReadThrough :one
INSERT INTO fanfic_reading_progress (user_id, fanfic_id, chapter_number, read_through, updated_at)
VALUES (sqlc.arg(user_id), sqlc.arg(fanfic_id), sqlc.arg(read_through), sqlc.arg(read_through), NOW())
ON CONFLICT (user_id, fanfic_id) DO UPDATE SET
    read_through = GREATEST(fanfic_reading_progress.read_through, EXCLUDED.read_through),
    updated_at = NOW()
RETURNING chapter_number, read_through, updated_at;

-- name: MarkFanficUnreadFrom :one
UPDATE fanfic_reading_progress SET
    read_through = LEAST(read_through, sqlc.arg(from_chapter)::int - 1),
    chapter_number = LEAST(chapter_number, sqlc.arg(from_chapter)::int),
    updated_at = NOW()
WHERE user_id = sqlc.arg(user_id) AND fanfic_id = sqlc.arg(fanfic_id)
RETURNING chapter_number, read_through, updated_at;

-- name: DeleteFanficReadingProgress :exec
DELETE FROM fanfic_reading_progress WHERE user_id = $1 AND fanfic_id = $2;

-- name: CountReadingShelf :one
SELECT COUNT(*) FILTER (WHERE reader_sees_story(f.user_id, f.rating, f.language, sqlc.arg(user_id)::uuid, sqlc.arg(hides_mature)::boolean, sqlc.arg(languages)::text[]))::int AS shown,
       COUNT(*) FILTER (WHERE NOT reader_sees_story(f.user_id, f.rating, f.language, sqlc.arg(user_id)::uuid, sqlc.arg(hides_mature)::boolean, sqlc.arg(languages)::text[]))::int AS hidden
FROM fanfic_reading_progress rp
JOIN fanfics f ON f.id = rp.fanfic_id
WHERE rp.user_id = sqlc.arg(user_id)
  AND (rp.read_through >= GREATEST(1, (SELECT COUNT(*) FROM fanfic_chapters ch WHERE ch.fanfic_id = f.id))) = sqlc.arg(finished)::boolean
  AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, sqlc.arg(user_id)::uuid, TRUE, sqlc.arg(blocked)::uuid[])
  AND (sqlc.arg(search)::text = ''
       OR f.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR f.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text));

-- name: ListReadingShelf :many
SELECT rp.fanfic_id, rp.chapter_number, rp.read_through, rp.updated_at FROM fanfic_reading_progress rp
JOIN fanfics f ON f.id = rp.fanfic_id
WHERE rp.user_id = sqlc.arg(user_id)
  AND (rp.read_through >= GREATEST(1, (SELECT COUNT(*) FROM fanfic_chapters ch WHERE ch.fanfic_id = f.id))) = sqlc.arg(finished)::boolean
  AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, sqlc.arg(user_id)::uuid, TRUE, sqlc.arg(blocked)::uuid[])
  AND reader_sees_story(f.user_id, f.rating, f.language, sqlc.arg(user_id)::uuid, sqlc.arg(hides_mature)::boolean, sqlc.arg(languages)::text[])
  AND (sqlc.arg(search)::text = ''
       OR f.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR f.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text))
ORDER BY rp.updated_at DESC, rp.fanfic_id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: DeleteFanficViewsBefore :execrows
DELETE FROM fanfic_views WHERE viewed_at < $1;

-- name: ListSitemapFanficStarts :many
SELECT numbered.created_at, numbered.id
FROM (
    SELECT f.created_at, f.id, row_number() OVER (ORDER BY f.created_at, f.id) AS position
    FROM fanfics f
    WHERE f.status <> 'draft' AND f.visibility = 'public'
) numbered
WHERE (numbered.position - 1) % sqlc.arg(every)::bigint = 0
ORDER BY numbered.created_at, numbered.id;

-- name: ListSitemapFanfics :many
SELECT id, edited_at FROM fanfics
WHERE status <> 'draft' AND visibility = 'public'
  AND (created_at, id) >= (sqlc.arg(start_created_at)::timestamptz, sqlc.arg(start_id)::uuid)
ORDER BY created_at, id
LIMIT sqlc.arg(row_limit);

-- name: ListFanficIDsByAuthor :many
SELECT id FROM fanfics WHERE user_id = $1 ORDER BY created_at, id;

-- name: AppendFanficCharacter :execrows
INSERT INTO fanfic_characters (fanfic_id, character_id, position)
SELECT sqlc.arg(fanfic_id)::uuid, sqlc.arg(character_id)::uuid, COALESCE(MAX(fc.position) + 1, 0)
FROM fanfic_characters fc
WHERE fc.fanfic_id = sqlc.arg(fanfic_id)::uuid
HAVING COALESCE(MAX(fc.position) + 1, 0) <= 3
ON CONFLICT DO NOTHING;

-- name: JoinFanficPairings :exec
INSERT INTO fanfic_pairing_characters (fanfic_id, position, character_id)
SELECT p.fanfic_id, p.position, sqlc.arg(character_id)::uuid
FROM fanfic_pairings p
WHERE p.fanfic_id = sqlc.arg(fanfic_id)::uuid AND p.position = ANY(sqlc.arg(positions)::smallint[])
ON CONFLICT DO NOTHING;

-- name: RepointFanficCategories :exec
UPDATE fanfic_categories fc SET category_id = sqlc.arg(target_id)
WHERE fc.category_id = sqlc.arg(source_id)
  AND NOT EXISTS (SELECT 1 FROM fanfic_categories x WHERE x.fanfic_id = fc.fanfic_id AND x.category_id = sqlc.arg(target_id));

-- name: RefileStoriesByCharacters :many
WITH placed AS (
    SELECT fc.fanfic_id,
           bool_or(ch.category_id = sqlc.arg(target_id)::uuid) AS has_target,
           bool_or(ch.category_id = sqlc.arg(source_id)::uuid) AS has_source
    FROM fanfic_categories fc
    JOIN fanfic_characters fch ON fch.fanfic_id = fc.fanfic_id
    JOIN characters ch ON ch.id = fch.character_id
    WHERE fc.category_id = sqlc.arg(source_id)::uuid
    GROUP BY fc.fanfic_id
), moved AS (
    UPDATE fanfic_categories fc SET category_id = sqlc.arg(target_id)::uuid
    FROM placed p
    WHERE fc.fanfic_id = p.fanfic_id AND fc.category_id = sqlc.arg(source_id)::uuid AND p.has_target AND NOT p.has_source
    RETURNING fc.fanfic_id
), crossed AS (
    INSERT INTO fanfic_categories (fanfic_id, category_id, position)
    SELECT p.fanfic_id, sqlc.arg(target_id)::uuid, 1 - filed.position
    FROM placed p
    JOIN fanfic_categories filed ON filed.fanfic_id = p.fanfic_id
    WHERE p.has_target AND p.has_source
      AND (SELECT count(*) FROM fanfic_categories x WHERE x.fanfic_id = p.fanfic_id) = 1
    RETURNING fanfic_id
)
SELECT f.id, f.user_id, f.title
FROM fanfics f
WHERE f.id IN (SELECT fanfic_id FROM moved UNION SELECT fanfic_id FROM crossed);

-- name: DeleteFanficCategoriesFor :exec
DELETE FROM fanfic_categories WHERE category_id = $1;

-- name: RepointFanficCharacters :exec
UPDATE fanfic_characters fc SET character_id = sqlc.arg(target_id)
WHERE fc.character_id = sqlc.arg(source_id)
  AND NOT EXISTS (SELECT 1 FROM fanfic_characters x WHERE x.fanfic_id = fc.fanfic_id AND x.character_id = sqlc.arg(target_id));

-- name: RepointFanficPairingCharacters :exec
INSERT INTO fanfic_pairing_characters (fanfic_id, position, character_id)
SELECT pc.fanfic_id, pc.position, sqlc.arg(target_id)::uuid
FROM fanfic_pairing_characters pc
WHERE pc.character_id = sqlc.arg(source_id)::uuid
ON CONFLICT DO NOTHING;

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

-- name: CountWranglingStories :one
SELECT COUNT(*)
FROM fanfic_categories fc
JOIN fanfics f ON f.id = fc.fanfic_id
JOIN users u ON u.id = f.user_id
WHERE fc.category_id = sqlc.arg(category_id)::uuid
  AND (sqlc.arg(author)::text = '' OR u.username::text = sqlc.arg(author)::text)
  AND (sqlc.arg(search)::text = ''
       OR f.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR f.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text));

-- name: ListWranglingStories :many
SELECT f.id, f.title, f.status, f.created_at, u.username::text AS author_username, COALESCE(u.display_name, '')::text AS author_display_name,
       COALESCE((SELECT array_agg(ch.name::text ORDER BY fch.position)
                 FROM fanfic_characters fch
                 JOIN characters ch ON ch.id = fch.character_id
                 WHERE fch.fanfic_id = f.id AND ch.category_id = sqlc.arg(category_id)::uuid), '{}')::text[] AS character_names
FROM fanfic_categories fc
JOIN fanfics f ON f.id = fc.fanfic_id
JOIN users u ON u.id = f.user_id
WHERE fc.category_id = sqlc.arg(category_id)::uuid
  AND (sqlc.arg(author)::text = '' OR u.username::text = sqlc.arg(author)::text)
  AND (sqlc.arg(search)::text = ''
       OR f.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR f.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text))
ORDER BY f.created_at DESC, f.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: ListWranglingStoryIDs :many
SELECT f.id
FROM fanfic_categories fc
JOIN fanfics f ON f.id = fc.fanfic_id
JOIN users u ON u.id = f.user_id
WHERE fc.category_id = sqlc.arg(category_id)::uuid
  AND (COALESCE(cardinality(sqlc.arg(fanfic_ids)::uuid[]), 0) = 0 OR f.id = ANY(sqlc.arg(fanfic_ids)::uuid[]))
  AND (sqlc.arg(author)::text = '' OR u.username::text = sqlc.arg(author)::text)
  AND (sqlc.arg(search)::text = ''
       OR f.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR f.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text));

-- name: ListCharactersOfStories :many
SELECT ch.id, ch.name::text AS name, ch.status::text AS status,
       EXISTS (SELECT 1 FROM external_characters ec WHERE ec.character_id = ch.id) AS official,
       COUNT(DISTINCT fch.fanfic_id)::bigint AS story_count
FROM fanfic_characters fch
JOIN characters ch ON ch.id = fch.character_id
WHERE fch.fanfic_id = ANY(sqlc.arg(fanfic_ids)::uuid[]) AND ch.category_id = sqlc.arg(category_id)::uuid
GROUP BY ch.id
ORDER BY ch.name;

-- name: RefileFanficsToCategory :many
WITH moved AS (
    UPDATE fanfic_categories fc SET category_id = sqlc.arg(target_id)::uuid
    WHERE fc.category_id = sqlc.arg(source_id)::uuid AND fc.fanfic_id = ANY(sqlc.arg(fanfic_ids)::uuid[])
      AND NOT EXISTS (SELECT 1 FROM fanfic_categories x WHERE x.fanfic_id = fc.fanfic_id AND x.category_id = sqlc.arg(target_id)::uuid)
    RETURNING fc.fanfic_id
), dropped AS (
    DELETE FROM fanfic_categories fc
    WHERE fc.category_id = sqlc.arg(source_id)::uuid AND fc.fanfic_id = ANY(sqlc.arg(fanfic_ids)::uuid[])
      AND EXISTS (SELECT 1 FROM fanfic_categories x WHERE x.fanfic_id = fc.fanfic_id AND x.category_id = sqlc.arg(target_id)::uuid)
    RETURNING fc.fanfic_id
)
SELECT f.id, f.user_id, f.title
FROM fanfics f
WHERE f.id IN (SELECT fanfic_id FROM moved UNION SELECT fanfic_id FROM dropped);

-- name: JoinStoryPairingsAs :exec
INSERT INTO fanfic_pairing_characters (fanfic_id, position, character_id)
SELECT pc.fanfic_id, pc.position, sqlc.arg(target_id)::uuid
FROM fanfic_pairing_characters pc
WHERE pc.character_id = sqlc.arg(source_id)::uuid AND pc.fanfic_id = ANY(sqlc.arg(fanfic_ids)::uuid[])
  AND EXISTS (SELECT 1 FROM fanfic_characters x WHERE x.fanfic_id = pc.fanfic_id AND x.character_id = sqlc.arg(target_id)::uuid)
ON CONFLICT DO NOTHING;

-- name: RepointStoryCharacters :exec
UPDATE fanfic_characters fc SET character_id = sqlc.arg(target_id)::uuid
WHERE fc.character_id = sqlc.arg(source_id)::uuid AND fc.fanfic_id = ANY(sqlc.arg(fanfic_ids)::uuid[])
  AND NOT EXISTS (SELECT 1 FROM fanfic_characters x WHERE x.fanfic_id = fc.fanfic_id AND x.character_id = sqlc.arg(target_id)::uuid);

-- name: DeleteStoryCharacters :exec
DELETE FROM fanfic_characters WHERE character_id = sqlc.arg(character_id)::uuid AND fanfic_id = ANY(sqlc.arg(fanfic_ids)::uuid[]);

-- name: CountStoriesWithCharacter :one
SELECT COUNT(*) FROM fanfic_characters
WHERE character_id = sqlc.arg(character_id)::uuid AND NOT (fanfic_id = ANY(COALESCE(sqlc.arg(except_ids)::uuid[], '{}')));
