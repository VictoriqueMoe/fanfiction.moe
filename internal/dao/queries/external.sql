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
