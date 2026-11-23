-- name: UpsertExternalListings :execrows
INSERT INTO external_titles (kind, external_id, media_type, title, title_en, title_ja, popularity, start_year, airing, from_list)
SELECT (sqlc.arg(kinds)::text[])[i],
       (sqlc.arg(external_ids)::text[])[i],
       sqlc.arg(media_type)::text,
       (sqlc.arg(titles)::text[])[i],
       (sqlc.arg(titles_en)::text[])[i],
       (sqlc.arg(titles_ja)::text[])[i],
       (sqlc.arg(popularities)::int[])[i],
       NULLIF((sqlc.arg(start_years)::int[])[i], 0),
       (sqlc.arg(airings)::boolean[])[i],
       TRUE
FROM generate_subscripts(sqlc.arg(kinds)::text[], 1) AS i
ON CONFLICT (kind, external_id) DO UPDATE
SET popularity = EXCLUDED.popularity,
    airing = EXCLUDED.airing,
    start_year = COALESCE(external_titles.start_year, EXCLUDED.start_year),
    from_list = TRUE
WHERE (external_titles.popularity, external_titles.airing, external_titles.start_year, external_titles.from_list)
      IS DISTINCT FROM (EXCLUDED.popularity, EXCLUDED.airing, COALESCE(external_titles.start_year, EXCLUDED.start_year), TRUE);

-- name: RankExternalListings :execrows
WITH ranked AS (
    SELECT DISTINCT t.kind, t.popularity, percent_rank() OVER (PARTITION BY t.kind ORDER BY t.popularity)::real AS list_rank
    FROM external_titles t
    WHERE t.media_type = sqlc.arg(media_type)::text AND t.from_list
), stale AS (
    DELETE FROM external_popularity_ranks old
    WHERE old.kind IN (SELECT DISTINCT listed.kind FROM external_titles listed WHERE listed.media_type = sqlc.arg(media_type)::text)
      AND NOT EXISTS (SELECT 1 FROM ranked WHERE ranked.kind = old.kind AND ranked.popularity = old.popularity)
)
INSERT INTO external_popularity_ranks AS r (kind, popularity, list_rank)
SELECT ranked.kind, ranked.popularity, ranked.list_rank FROM ranked
ON CONFLICT (kind, popularity) DO UPDATE SET list_rank = EXCLUDED.list_rank
WHERE r.list_rank IS DISTINCT FROM EXCLUDED.list_rank;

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

-- name: AddListedTitleStub :exec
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
       t.parent_kind, t.parent_external_id, t.fetched_at, t.queued_at, t.category_id, t.linked, t.popularity,
       ARRAY(SELECT c.source || ':' || c.source_id FROM external_title_characters c WHERE c.kind = t.kind AND c.external_id = t.external_id ORDER BY 1)::text[] AS cast_keys,
       COALESCE(rel.related_kinds, '{}')::text[] AS related_kinds,
       COALESCE(rel.related_ids, '{}')::text[] AS related_ids
FROM franchise f
JOIN external_titles t ON t.kind = f.kind AND t.external_id = f.external_id
LEFT JOIN LATERAL (
    SELECT array_agg(o.kind ORDER BY o.kind, o.external_id) AS related_kinds,
           array_agg(o.external_id ORDER BY o.kind, o.external_id) AS related_ids
    FROM (
        SELECT DISTINCT
               CASE WHEN r.kind = t.kind AND r.external_id = t.external_id THEN r.related_kind ELSE r.kind END AS kind,
               CASE WHEN r.kind = t.kind AND r.external_id = t.external_id THEN r.related_external_id ELSE r.external_id END AS external_id
        FROM external_title_relations r
        WHERE (r.kind = t.kind AND r.external_id = t.external_id)
           OR (r.related_kind = t.kind AND r.related_external_id = t.external_id)
    ) o
) rel ON TRUE
ORDER BY t.kind, t.external_id;

-- name: ListListedCategoryTitles :many
SELECT t.kind, t.external_id, t.media_type, t.title, t.title_en, t.title_ja, t.synonyms, t.start_year,
       t.parent_kind, t.parent_external_id, t.fetched_at, t.queued_at, t.category_id, t.linked, t.popularity,
       ARRAY(SELECT c.source || ':' || c.source_id FROM external_title_characters c WHERE c.kind = t.kind AND c.external_id = t.external_id ORDER BY 1)::text[] AS cast_keys,
       COALESCE(rel.related_kinds, '{}')::text[] AS related_kinds,
       COALESCE(rel.related_ids, '{}')::text[] AS related_ids
FROM external_titles t
LEFT JOIN LATERAL (
    SELECT array_agg(o.kind ORDER BY o.kind, o.external_id) AS related_kinds,
           array_agg(o.external_id ORDER BY o.kind, o.external_id) AS related_ids
    FROM (
        SELECT DISTINCT
               CASE WHEN r.kind = t.kind AND r.external_id = t.external_id THEN r.related_kind ELSE r.kind END AS kind,
               CASE WHEN r.kind = t.kind AND r.external_id = t.external_id THEN r.related_external_id ELSE r.external_id END AS external_id
        FROM external_title_relations r
        WHERE (r.kind = t.kind AND r.external_id = t.external_id)
           OR (r.related_kind = t.kind AND r.related_external_id = t.external_id)
    ) o
) rel ON TRUE
WHERE t.category_id = sqlc.arg(category_id)::uuid
ORDER BY t.kind, t.external_id;

-- name: ListListedCategoriesWithTitles :many
SELECT DISTINCT c.id
FROM external_titles t
JOIN categories c ON c.id = t.category_id
WHERE c.merged_into IS NULL
ORDER BY c.id;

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
SELECT kind, external_id, media_type, title, title_en, title_ja, synonyms, start_year,
       parent_kind, parent_external_id, fetched_at, queued_at, category_id, linked, popularity
FROM external_titles
WHERE lower(title) = lower(sqlc.arg(name)::text) OR (title_en <> '' AND lower(title_en) = lower(sqlc.arg(name)::text))
ORDER BY popularity DESC
LIMIT 1;

-- name: FindUnclaimedListedTitleByName :one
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

-- name: MapListedCharacters :exec
INSERT INTO external_characters (source, source_id, character_id)
SELECT DISTINCT ON (tc.source, tc.source_id) tc.source, tc.source_id, ch.id
FROM external_title_characters tc
JOIN (SELECT (sqlc.arg(kinds)::text[])[i] AS kind, (sqlc.arg(external_ids)::text[])[i] AS external_id
      FROM generate_subscripts(sqlc.arg(kinds)::text[], 1) AS i) AS chain
  ON chain.kind = tc.kind AND chain.external_id = tc.external_id
JOIN characters ch ON ch.category_id = sqlc.arg(category_id)::uuid AND ch.merged_into IS NULL AND NOT ch.is_original
                  AND (ch.name = tc.name::citext OR ch.name = ANY(tc.aliases::citext[]))
ORDER BY tc.source, tc.source_id, (ch.name = tc.name::citext) DESC, tc.position
ON CONFLICT (source, source_id) DO NOTHING;

-- name: GetListedCharacterSource :one
SELECT ec.source, ec.source_id, (ec.details_fetched_at IS NOT NULL)::boolean AS details_fetched,
       COALESCE(c.media_type, '')::text AS media_type
FROM external_characters ec
JOIN characters ch ON ch.id = ec.character_id
JOIN categories c ON c.id = ch.category_id
WHERE ec.character_id = $1
ORDER BY ec.source, ec.source_id
LIMIT 1;

-- name: MarkListedCharacterDetailsFetched :exec
UPDATE external_characters SET details_fetched_at = NOW() WHERE character_id = $1;
