-- name: SaveListedEntry :exec
INSERT INTO external_titles (kind, external_id, media_type, title, title_en, title_ja, synonyms, popularity, start_year, airing, parent_kind, parent_external_id, fetched_at)
VALUES (sqlc.arg(kind)::text, sqlc.arg(external_id)::text, sqlc.arg(media_type)::text, sqlc.arg(title)::text, sqlc.arg(title_en)::text,
        sqlc.arg(title_ja)::text, sqlc.arg(synonyms)::text[], sqlc.arg(popularity)::int, sqlc.narg(start_year)::int, sqlc.arg(airing)::boolean,
        sqlc.narg(parent_kind)::text, sqlc.narg(parent_external_id)::text, NOW())
ON CONFLICT (kind, external_id) DO UPDATE
SET title = EXCLUDED.title,
    title_en = EXCLUDED.title_en,
    title_ja = EXCLUDED.title_ja,
    synonyms = EXCLUDED.synonyms,
    popularity = EXCLUDED.popularity,
    start_year = EXCLUDED.start_year,
    airing = EXCLUDED.airing,
    parent_kind = EXCLUDED.parent_kind,
    parent_external_id = EXCLUDED.parent_external_id,
    fetched_at = NOW(),
    queued_at = NULL;

-- name: AddListedParent :exec
INSERT INTO external_titles (kind, external_id, media_type, title, title_en, title_ja, start_year)
VALUES (sqlc.arg(kind)::text, sqlc.arg(external_id)::text, sqlc.arg(media_type)::text, sqlc.arg(title)::text,
        sqlc.arg(title_en)::text, sqlc.arg(title_ja)::text, sqlc.narg(start_year)::int)
ON CONFLICT (kind, external_id) DO NOTHING;

-- name: DeleteListedTitleCharacters :exec
DELETE FROM external_title_characters WHERE kind = $1 AND external_id = $2;

-- name: AddListedTitleCharacters :exec
INSERT INTO external_title_characters (kind, external_id, source, source_id, name, aliases, position)
SELECT sqlc.arg(kind)::text,
       sqlc.arg(external_id)::text,
       (sqlc.arg(sources)::text[])[i],
       (sqlc.arg(source_ids)::text[])[i],
       (sqlc.arg(names)::text[])[i],
       ARRAY(SELECT jsonb_array_elements_text(((sqlc.arg(aliases)::text[])[i])::jsonb)),
       i - 1
FROM generate_subscripts(sqlc.arg(source_ids)::text[], 1) AS i
ON CONFLICT (kind, external_id, source, source_id) DO NOTHING;

-- name: DeleteListedRelations :exec
DELETE FROM external_title_relations WHERE kind = $1 AND external_id = $2;

-- name: AddListedRelations :exec
INSERT INTO external_title_relations (kind, external_id, related_kind, related_external_id)
SELECT sqlc.arg(kind)::text, sqlc.arg(external_id)::text, (sqlc.arg(related_kinds)::text[])[i], (sqlc.arg(related_external_ids)::text[])[i]
FROM generate_subscripts(sqlc.arg(related_kinds)::text[], 1) AS i
ON CONFLICT DO NOTHING;

-- name: ListListedFranchise :many
WITH RECURSIVE franchise(kind, external_id) AS (
    SELECT sqlc.arg(kind)::text, sqlc.arg(external_id)::text
    UNION
    SELECT CASE WHEN r.kind = f.kind AND r.external_id = f.external_id THEN r.related_kind ELSE r.kind END,
           CASE WHEN r.kind = f.kind AND r.external_id = f.external_id THEN r.related_external_id ELSE r.external_id END
    FROM franchise f
    JOIN external_title_relations r
      ON (r.kind = f.kind AND r.external_id = f.external_id)
      OR (r.related_kind = f.kind AND r.related_external_id = f.external_id)
)
SELECT t.kind, t.external_id, t.media_type, t.title, t.title_en, t.title_ja, t.synonyms, t.start_year,
       t.parent_kind, t.parent_external_id, t.fetched_at, t.queued_at, t.category_id, t.linked, t.popularity
FROM franchise f
JOIN external_titles t ON t.kind = f.kind AND t.external_id = f.external_id
ORDER BY t.kind, t.external_id;

-- name: MarkListedFetched :exec
UPDATE external_titles SET fetched_at = NOW(), queued_at = NULL
WHERE kind = sqlc.arg(kind)::text AND external_id = ANY(sqlc.arg(external_ids)::text[]);

-- name: ListListedQueue :many
SELECT t.kind, t.external_id FROM external_titles t
WHERE t.queued_at IS NOT NULL
ORDER BY t.queued_at
LIMIT sqlc.arg(row_limit)::int;

-- name: CountListedTitles :many
SELECT kind,
       COUNT(*) FILTER (WHERE fetched_at IS NOT NULL)::int AS fetched,
       COUNT(*) FILTER (WHERE queued_at IS NOT NULL)::int AS queued,
       COUNT(*) FILTER (WHERE fetched_at IS NULL AND queued_at IS NULL)::int AS unfetched
FROM external_titles
GROUP BY kind;

-- name: AnyListedQueued :one
SELECT EXISTS (SELECT 1 FROM external_titles WHERE media_type = $1 AND queued_at IS NOT NULL);

-- name: ListListedUnfetched :many
SELECT t.kind, t.external_id FROM external_titles t
WHERE t.kind = sqlc.arg(kind)::text AND t.fetched_at IS NULL AND t.queued_at IS NULL
ORDER BY t.from_list DESC, t.popularity DESC
LIMIT sqlc.arg(row_limit)::int;

-- name: QueueListedTitle :exec
UPDATE external_titles SET queued_at = COALESCE(queued_at, NOW())
WHERE kind = $1 AND external_id = $2;

-- name: GetListedTitle :one
SELECT kind, external_id, media_type, title, title_en, title_ja, synonyms, start_year,
       parent_kind, parent_external_id, fetched_at, queued_at, category_id, linked, popularity
FROM external_titles
WHERE kind = $1 AND external_id = $2;

-- name: LockListedTitle :one
SELECT kind, external_id, media_type, title, title_en, title_ja, synonyms, start_year,
       parent_kind, parent_external_id, fetched_at, queued_at, category_id, linked, popularity
FROM external_titles
WHERE kind = $1 AND external_id = $2
FOR UPDATE;

-- name: FindListedTitleByName :one
SELECT kind, external_id FROM external_titles
WHERE lower(title) = lower(sqlc.arg(name)::text) OR (title_en <> '' AND lower(title_en) = lower(sqlc.arg(name)::text))
ORDER BY popularity DESC
LIMIT 1;

-- name: FindUnlinkedListedTitleByName :one
SELECT kind, external_id FROM external_titles
WHERE category_id IS NULL
  AND media_type = sqlc.arg(media_type)::text
  AND (lower(title) = lower(sqlc.arg(name)::text) OR (title_en <> '' AND lower(title_en) = lower(sqlc.arg(name)::text)))
ORDER BY popularity DESC
LIMIT 1;

-- name: SetListedTitleCategory :exec
UPDATE external_titles SET category_id = sqlc.arg(category_id)::uuid
WHERE kind = sqlc.arg(kind)::text AND external_id = sqlc.arg(external_id)::text;

-- name: ListUnlinkedListedTitles :many
SELECT kind, external_id FROM external_titles
WHERE category_id IS NOT NULL AND NOT linked
ORDER BY listed_at;

-- name: LinkListedTitles :exec
UPDATE external_titles t SET category_id = sqlc.arg(category_id)::uuid, linked = sqlc.arg(linked)::boolean
FROM (SELECT (sqlc.arg(kinds)::text[])[i] AS kind, (sqlc.arg(external_ids)::text[])[i] AS external_id
      FROM generate_subscripts(sqlc.arg(kinds)::text[], 1) AS i) AS chain
WHERE t.kind = chain.kind AND t.external_id = chain.external_id;

-- name: RepointListedTitles :exec
UPDATE external_titles SET category_id = sqlc.arg(target_id)::uuid WHERE category_id = sqlc.arg(source_id)::uuid;

-- name: AddListedTitleWaiter :exec
INSERT INTO external_title_waiters (kind, external_id, user_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: ListListedTitleWaiters :many
SELECT DISTINCT w.user_id
FROM external_title_waiters w
JOIN (SELECT (sqlc.arg(kinds)::text[])[i] AS kind, (sqlc.arg(external_ids)::text[])[i] AS external_id
      FROM generate_subscripts(sqlc.arg(kinds)::text[], 1) AS i) AS chain
  ON w.kind = chain.kind AND w.external_id = chain.external_id;

-- name: TakeListedTitleWaiters :many
WITH taken AS (
    DELETE FROM external_title_waiters w
    USING (SELECT (sqlc.arg(kinds)::text[])[i] AS kind, (sqlc.arg(external_ids)::text[])[i] AS external_id
           FROM generate_subscripts(sqlc.arg(kinds)::text[], 1) AS i) AS chain
    WHERE w.kind = chain.kind AND w.external_id = chain.external_id
    RETURNING w.user_id
)
SELECT DISTINCT user_id FROM taken;

-- name: FindListedFandom :one
SELECT c.id,
       EXISTS (SELECT 1 FROM external_titles t WHERE t.category_id = c.id)::boolean AS from_external
FROM categories c
WHERE c.kind = 'media' AND c.merged_into IS NULL
  AND c.media_type = sqlc.arg(media_type)::text AND c.name = sqlc.arg(name)::citext;

-- name: InsertListedFandom :one
INSERT INTO categories (kind, media_type, name, status)
VALUES ('media', sqlc.arg(media_type)::text, sqlc.arg(name)::text, 'reviewed')
RETURNING id;

-- name: ReviewListedFandom :exec
UPDATE categories SET status = 'reviewed' WHERE id = $1;

-- name: AddListedFandomAliases :exec
INSERT INTO category_aliases (category_id, alias)
SELECT sqlc.arg(category_id)::uuid, alias
FROM unnest(sqlc.arg(aliases)::text[]) AS alias
WHERE alias <> ''
  AND NOT EXISTS (SELECT 1 FROM categories c WHERE c.id = sqlc.arg(category_id)::uuid AND c.name = alias::citext)
ON CONFLICT DO NOTHING;

-- name: InsertListedCharacters :exec
WITH chain AS (
    SELECT (sqlc.arg(kinds)::text[])[i] AS kind, (sqlc.arg(external_ids)::text[])[i] AS external_id
    FROM generate_subscripts(sqlc.arg(kinds)::text[], 1) AS i
), source AS (
    SELECT DISTINCT ON (tc.source, tc.source_id) tc.source, tc.source_id, tc.name, tc.aliases
    FROM external_title_characters tc
    JOIN chain ON chain.kind = tc.kind AND chain.external_id = tc.external_id
    ORDER BY tc.source, tc.source_id, tc.position
)
INSERT INTO characters (category_id, name, status)
SELECT sqlc.arg(category_id)::uuid, source.name, 'reviewed'
FROM source
WHERE NOT EXISTS (SELECT 1 FROM external_characters ec WHERE ec.source = source.source AND ec.source_id = source.source_id)
  AND NOT EXISTS (SELECT 1 FROM characters typed
                  WHERE typed.category_id = sqlc.arg(category_id)::uuid AND typed.merged_into IS NULL AND NOT typed.is_original
                    AND typed.name = ANY(source.aliases::citext[]))
ON CONFLICT (category_id, name) WHERE merged_into IS NULL AND NOT is_original
DO UPDATE SET status = 'reviewed';

-- name: MapListedCharacters :exec
WITH chain AS (
    SELECT (sqlc.arg(kinds)::text[])[i] AS kind, (sqlc.arg(external_ids)::text[])[i] AS external_id
    FROM generate_subscripts(sqlc.arg(kinds)::text[], 1) AS i
), source AS (
    SELECT DISTINCT ON (tc.source, tc.source_id) tc.source, tc.source_id, tc.name, tc.aliases
    FROM external_title_characters tc
    JOIN chain ON chain.kind = tc.kind AND chain.external_id = tc.external_id
    ORDER BY tc.source, tc.source_id, tc.position
)
INSERT INTO external_characters (source, source_id, character_id)
SELECT DISTINCT ON (source.source, source.source_id) source.source, source.source_id, ch.id
FROM source
JOIN characters ch ON ch.category_id = sqlc.arg(category_id)::uuid AND ch.merged_into IS NULL AND NOT ch.is_original
                  AND (ch.name = source.name::citext OR ch.name = ANY(source.aliases::citext[]))
ORDER BY source.source, source.source_id, (ch.name = source.name::citext) DESC
ON CONFLICT (source, source_id) DO NOTHING;

-- name: ReviewListedCharacters :exec
UPDATE characters SET status = 'reviewed'
WHERE status <> 'reviewed'
  AND id IN (
    SELECT ec.character_id
    FROM external_characters ec
    JOIN external_title_characters tc ON tc.source = ec.source AND tc.source_id = ec.source_id
    JOIN (SELECT (sqlc.arg(kinds)::text[])[i] AS kind, (sqlc.arg(external_ids)::text[])[i] AS external_id
          FROM generate_subscripts(sqlc.arg(kinds)::text[], 1) AS i) AS chain
      ON chain.kind = tc.kind AND chain.external_id = tc.external_id
  );

-- name: AddListedCharacterAliases :exec
WITH chain AS (
    SELECT (sqlc.arg(kinds)::text[])[i] AS kind, (sqlc.arg(external_ids)::text[])[i] AS external_id
    FROM generate_subscripts(sqlc.arg(kinds)::text[], 1) AS i
)
INSERT INTO character_aliases (character_id, alias)
SELECT DISTINCT COALESCE(ch.merged_into, ch.id), alias
FROM external_title_characters tc
JOIN chain ON chain.kind = tc.kind AND chain.external_id = tc.external_id
JOIN external_characters ec ON ec.source = tc.source AND ec.source_id = tc.source_id
JOIN characters ch ON ch.id = ec.character_id
CROSS JOIN LATERAL unnest(tc.aliases || tc.name) AS alias
WHERE alias <> '' AND alias::citext <> ch.name
ON CONFLICT DO NOTHING;
