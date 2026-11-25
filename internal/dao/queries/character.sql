-- name: ListCharactersByCategory :many
SELECT ch.id, ch.category_id, ch.name::text AS name, ch.is_original, ch.fan_made, ch.owner_id, ch.status,
       COALESCE(o.username, '')::text AS owner_username,
       ch.description, ch.image_url, ch.image_thumbnail_url, ch.is_open
FROM characters ch
LEFT JOIN users o ON o.id = ch.owner_id
WHERE ch.category_id = ANY(sqlc.arg(category_ids)::uuid[]) AND ch.merged_into IS NULL
ORDER BY ch.name;

-- name: ListCharacterAliases :many
SELECT character_id, alias::text AS alias FROM character_aliases
WHERE character_id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY alias;

-- name: GetCharacter :one
SELECT ch.id, ch.category_id, ch.name::text AS name, ch.is_original, ch.fan_made, ch.owner_id, ch.status, ch.merged_into,
       COALESCE(o.username, '')::text AS owner_username,
       ch.description, ch.image_url, ch.image_thumbnail_url, ch.is_open, ch.backstory,
       ch.image_credit, ch.image_source_url,
       un.owner_id AS universe_owner_id,
       ARRAY(SELECT a.alias::text FROM character_aliases a WHERE a.character_id = ch.id ORDER BY a.alias)::text[] AS aliases,
       COALESCE((SELECT json_agg(json_build_object(
                            'CharacterID', r.character_id, 'RelatedID', r.related_id, 'Label', r.label,
                            'CharacterName', a.name::text, 'RelatedName', b.name::text
                        ) ORDER BY r.label, b.name)
                 FROM character_relationships r
                 JOIN characters a ON a.id = r.character_id
                 JOIN characters b ON b.id = r.related_id
                 WHERE r.character_id = ch.id OR r.related_id = ch.id), '[]')::json AS relationships
FROM characters ch
LEFT JOIN categories c ON c.id = ch.category_id
LEFT JOIN universes un ON un.id = c.universe_id
LEFT JOIN users o ON o.id = ch.owner_id
WHERE ch.id = $1;

-- name: ListCharactersByIDs :many
SELECT ch.id, ch.category_id, ch.name::text AS name, ch.is_original, ch.fan_made, ch.owner_id, ch.status, ch.merged_into,
       COALESCE(o.username, '')::text AS owner_username,
       ch.description, ch.image_url, ch.image_thumbnail_url, ch.is_open
FROM characters ch
LEFT JOIN users o ON o.id = ch.owner_id
WHERE ch.id = ANY(sqlc.arg(ids)::uuid[]);

-- name: CharacterNameTaken :one
SELECT EXISTS (
    SELECT 1 FROM characters ch
    WHERE ch.category_id = sqlc.arg(category_id) AND ch.merged_into IS NULL
      AND (ch.name = sqlc.arg(name)::citext
           OR EXISTS (SELECT 1 FROM character_aliases a WHERE a.character_id = ch.id AND a.alias = sqlc.arg(name)::citext))
)::boolean AS taken;

-- name: CreateCharacter :one
INSERT INTO characters (category_id, name, is_original, owner_id, status, created_by)
VALUES (sqlc.narg(category_id), sqlc.arg(name), sqlc.arg(is_original), sqlc.narg(owner_id), sqlc.arg(status), sqlc.arg(created_by))
RETURNING id;

-- name: ListCharactersWithoutCategory :many
SELECT ch.id, ch.category_id, ch.name::text AS name, ch.is_original, ch.fan_made, ch.owner_id, ch.status, ch.merged_into,
       COALESCE(o.username, '')::text AS owner_username,
       ch.description, ch.image_url, ch.image_thumbnail_url, ch.is_open
FROM characters ch
LEFT JOIN users o ON o.id = ch.owner_id
WHERE ch.owner_id = $1 AND ch.category_id IS NULL AND ch.merged_into IS NULL
ORDER BY ch.name;

-- name: ListCharactersMergedInto :many
SELECT ch.id, ch.category_id, ch.name::text AS name, ch.is_original, ch.fan_made, ch.owner_id, ch.status, ch.merged_into,
       COALESCE(o.username, '')::text AS owner_username,
       ch.description, ch.image_url, ch.image_thumbnail_url, ch.is_open
FROM characters ch
LEFT JOIN users o ON o.id = ch.owner_id
WHERE ch.merged_into = $1;

-- name: ListCharactersOfUser :many
SELECT ch.id, ch.category_id, ch.name::text AS name, ch.is_original, ch.fan_made, ch.owner_id, ch.status, ch.merged_into,
       COALESCE(o.username, '')::text AS owner_username,
       ch.description, ch.image_url, ch.image_thumbnail_url, ch.is_open
FROM characters ch
LEFT JOIN users o ON o.id = ch.owner_id
WHERE ch.owner_id = sqlc.arg(user_id)::uuid
   OR ch.category_id IN (
       SELECT c.id FROM categories c JOIN universes u ON u.id = c.universe_id WHERE u.owner_id = sqlc.arg(user_id)::uuid
   );

-- name: ListCharacterPairings :many
SELECT partner.id AS partner_id, partner.name::text AS partner_name, counted.kind::text AS kind,
       counted.shown::bigint AS story_count, counted.hidden::bigint AS hidden_count
FROM character_pairing_stories(sqlc.arg(character_id)::uuid, sqlc.arg(reader)::uuid, sqlc.arg(hides_mature)::boolean,
                               sqlc.arg(languages)::text[], sqlc.arg(blocked)::uuid[]) counted
JOIN characters partner ON partner.id = counted.partner_id AND partner.merged_into IS NULL
WHERE counted.shown + counted.hidden > 0
  AND (sqlc.arg(search)::text = ''
       OR partner.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR partner.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text))
ORDER BY story_count DESC, partner.name, partner.id, kind
LIMIT sqlc.arg(row_limit)::int OFFSET sqlc.arg(row_offset)::int;

-- name: CountCharacterPairings :one
SELECT COUNT(*)::int
FROM character_pairing_stories(sqlc.arg(character_id)::uuid, sqlc.arg(reader)::uuid, sqlc.arg(hides_mature)::boolean,
                               sqlc.arg(languages)::text[], sqlc.arg(blocked)::uuid[]) counted
JOIN characters partner ON partner.id = counted.partner_id AND partner.merged_into IS NULL
WHERE counted.shown + counted.hidden > 0
  AND (sqlc.arg(search)::text = ''
       OR partner.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR partner.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text));

-- name: FindCharacterByName :one
SELECT ch.id
FROM characters ch
WHERE (ch.category_id = ANY(sqlc.arg(category_ids)::uuid[])
       OR (ch.category_id IS NULL AND ch.owner_id = sqlc.narg(owner_id)::uuid))
  AND ch.merged_into IS NULL
  AND (ch.name = sqlc.arg(name)::citext
       OR EXISTS (SELECT 1 FROM character_aliases a WHERE a.character_id = ch.id AND a.alias = sqlc.arg(name)::citext))
ORDER BY ch.is_original, (ch.status = 'reviewed') DESC, ch.created_at
LIMIT 1;

-- name: InsertListedCharacters :many
INSERT INTO characters (category_id, name, status)
SELECT DISTINCT ON (tc.name::citext) sqlc.arg(category_id)::uuid, tc.name, 'reviewed'
FROM external_title_characters tc
JOIN (SELECT (sqlc.arg(kinds)::text[])[i] AS kind, (sqlc.arg(external_ids)::text[])[i] AS external_id
      FROM generate_subscripts(sqlc.arg(kinds)::text[], 1) AS i) AS chain
  ON chain.kind = tc.kind AND chain.external_id = tc.external_id
LEFT JOIN external_characters ec ON ec.source = tc.source AND ec.source_id = tc.source_id
LEFT JOIN characters typed ON typed.category_id = sqlc.arg(category_id)::uuid AND typed.merged_into IS NULL AND NOT typed.is_original
                          AND typed.name = ANY(tc.aliases::citext[])
WHERE ec.source IS NULL AND typed.id IS NULL
ORDER BY tc.name::citext, tc.position
ON CONFLICT (category_id, name) WHERE merged_into IS NULL AND NOT is_original
DO UPDATE SET status = 'reviewed'
RETURNING id;

-- name: ReviewListedCharacters :many
UPDATE characters ch SET status = 'reviewed'
FROM external_characters ec
JOIN external_title_characters tc ON tc.source = ec.source AND tc.source_id = ec.source_id
JOIN (SELECT (sqlc.arg(kinds)::text[])[i] AS kind, (sqlc.arg(external_ids)::text[])[i] AS external_id
      FROM generate_subscripts(sqlc.arg(kinds)::text[], 1) AS i) AS chain
  ON chain.kind = tc.kind AND chain.external_id = tc.external_id
WHERE ch.id = ec.character_id AND ch.status <> 'reviewed'
RETURNING ch.id;

-- name: SaveListedCharacterDetails :exec
UPDATE characters
SET description = CASE WHEN description = '' THEN sqlc.arg(description)::text ELSE description END,
    backstory = CASE WHEN backstory = '' THEN sqlc.arg(backstory)::text ELSE backstory END,
    image_url = CASE WHEN image_url = '' THEN sqlc.arg(image_url)::text ELSE image_url END,
    image_thumbnail_url = CASE WHEN image_thumbnail_url = '' THEN sqlc.arg(image_url)::text ELSE image_thumbnail_url END,
    image_credit = CASE WHEN image_url = '' THEN sqlc.arg(image_credit)::text ELSE image_credit END,
    image_source_url = CASE WHEN image_url = '' THEN sqlc.arg(image_source_url)::text ELSE image_source_url END
WHERE id = sqlc.arg(character_id)::uuid;

-- name: AddListedCharacterAliases :many
INSERT INTO character_aliases (character_id, alias)
SELECT DISTINCT COALESCE(ch.merged_into, ch.id), alias
FROM external_title_characters tc
JOIN (SELECT (sqlc.arg(kinds)::text[])[i] AS kind, (sqlc.arg(external_ids)::text[])[i] AS external_id
      FROM generate_subscripts(sqlc.arg(kinds)::text[], 1) AS i) AS chain
  ON chain.kind = tc.kind AND chain.external_id = tc.external_id
JOIN external_characters ec ON ec.source = tc.source AND ec.source_id = tc.source_id
JOIN characters ch ON ch.id = ec.character_id
CROSS JOIN LATERAL unnest(tc.aliases || tc.name) AS alias
WHERE alias <> '' AND alias::citext <> ch.name
ON CONFLICT DO NOTHING
RETURNING character_id;

-- name: FindOrCreatePairing :one
WITH inserted AS (
    INSERT INTO pairings (first_character_id, second_character_id, kind)
    VALUES (sqlc.arg(first_character_id)::uuid, sqlc.arg(second_character_id)::uuid, sqlc.arg(kind)::text)
    ON CONFLICT (first_character_id, second_character_id, kind) DO NOTHING
    RETURNING id
)
SELECT id FROM inserted
UNION ALL
SELECT p.id FROM pairings p
WHERE p.first_character_id = sqlc.arg(first_character_id)::uuid AND p.second_character_id = sqlc.arg(second_character_id)::uuid
  AND p.kind = sqlc.arg(kind)::text
LIMIT 1;

-- name: GetPairing :one
SELECT p.id, p.first_character_id, p.second_character_id, p.kind,
       a.name::text AS first_name, b.name::text AS second_name,
       a.owner_id AS first_owner_id, b.owner_id AS second_owner_id
FROM pairings p
JOIN characters a ON a.id = p.first_character_id
JOIN characters b ON b.id = p.second_character_id
WHERE p.id = $1;

-- name: ListPairingsFor :many
SELECT p.id, p.first_character_id, p.second_character_id, p.kind,
       a.name::text AS first_name, b.name::text AS second_name,
       a.owner_id AS first_owner_id, b.owner_id AS second_owner_id
FROM pairings p
JOIN characters a ON a.id = p.first_character_id
JOIN characters b ON b.id = p.second_character_id
JOIN (SELECT (sqlc.arg(firsts)::uuid[])[i] AS first_id, (sqlc.arg(seconds)::uuid[])[i] AS second_id, (sqlc.arg(kinds)::text[])[i] AS kind
      FROM generate_subscripts(sqlc.arg(firsts)::uuid[], 1) AS i) AS wanted
  ON p.first_character_id = wanted.first_id AND p.second_character_id = wanted.second_id AND p.kind = wanted.kind;

-- name: UpdateCharacterProfile :execrows
UPDATE characters SET name = $2, description = $3, backstory = $4, is_open = $5, updated_at = NOW() WHERE id = $1;

-- name: CharacterInStories :one
SELECT EXISTS (SELECT 1 FROM fanfic_characters fc WHERE fc.character_id = $1)::boolean;

-- name: DeleteUnusedCharacter :execrows
DELETE FROM characters ch
WHERE ch.id = $1 AND NOT EXISTS (SELECT 1 FROM fanfic_characters fc WHERE fc.character_id = ch.id);

-- name: SetCharacterImage :exec
UPDATE characters SET image_url = $2, image_thumbnail_url = $3, image_credit = '', image_source_url = '', updated_at = NOW() WHERE id = $1;

-- name: ListCharactersRelatedTo :many
SELECT related_id AS id FROM character_relationships WHERE character_id = ANY(sqlc.arg(ids)::uuid[])
UNION
SELECT character_id FROM character_relationships WHERE related_id = ANY(sqlc.arg(ids)::uuid[]);

-- name: DeleteCharacterRelationships :many
DELETE FROM character_relationships WHERE character_id = $1 RETURNING related_id;

-- name: ReduceCharacterToName :exec
WITH unlinked AS (
    DELETE FROM character_relationships WHERE character_id = $1 OR related_id = $1
), unaliased AS (
    DELETE FROM character_aliases WHERE character_id = $1
)
UPDATE characters
SET description = '', backstory = '', image_url = '', image_thumbnail_url = '', image_credit = '', image_source_url = '', is_open = FALSE, updated_at = NOW()
WHERE id = $1;

-- name: AddCharacterRelationship :exec
INSERT INTO character_relationships (character_id, related_id, label) VALUES ($1, $2, $3);

-- name: ListCharacterNameClashes :many
SELECT s.id AS source_id, t.id AS target_id
FROM characters s
JOIN characters t ON t.category_id = sqlc.arg(target_category_id) AND t.name = s.name AND t.merged_into IS NULL AND NOT t.is_original
WHERE s.category_id = sqlc.arg(source_category_id) AND s.merged_into IS NULL AND NOT s.is_original;

-- name: MoveCharactersToCategory :exec
UPDATE characters ch SET category_id = sqlc.arg(target_category_id)
WHERE ch.category_id = sqlc.arg(source_category_id)
  AND (ch.is_original OR ch.merged_into IS NOT NULL OR NOT EXISTS (
      SELECT 1 FROM characters t
      WHERE t.category_id = sqlc.arg(target_category_id) AND t.name = ch.name AND t.merged_into IS NULL AND NOT t.is_original
  ));

-- name: MoveListedCharactersToCategory :many
UPDATE characters ch SET category_id = sqlc.arg(target_category_id)::uuid
WHERE ch.id IN (
    SELECT c.id
    FROM characters c
    JOIN external_characters ec ON ec.character_id = c.id
    JOIN external_title_characters tc ON tc.source = ec.source AND tc.source_id = ec.source_id
    JOIN external_titles t ON t.kind = tc.kind AND t.external_id = tc.external_id
    WHERE c.category_id = sqlc.arg(source_category_id)::uuid AND c.merged_into IS NULL AND NOT c.is_original
      AND NOT EXISTS (
          SELECT 1 FROM characters x
          WHERE x.category_id = sqlc.arg(target_category_id)::uuid AND x.name = c.name AND x.merged_into IS NULL AND NOT x.is_original
      )
    GROUP BY c.id
    HAVING count(*) FILTER (WHERE t.category_id = sqlc.arg(target_category_id)::uuid)
         > count(*) FILTER (WHERE t.category_id = sqlc.arg(source_category_id)::uuid)
)
RETURNING ch.id;

-- name: AddCharacterAlias :exec
INSERT INTO character_aliases (character_id, alias) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: MoveCharacterAliases :exec
INSERT INTO character_aliases (character_id, alias)
SELECT sqlc.arg(target_id), a.alias FROM character_aliases a WHERE a.character_id = sqlc.arg(source_id)
ON CONFLICT DO NOTHING;

-- name: AddMergedPairings :exec
INSERT INTO pairings (first_character_id, second_character_id, kind)
SELECT DISTINCT LEAST(o.other, sqlc.arg(target_id)::uuid), GREATEST(o.other, sqlc.arg(target_id)::uuid), o.kind
FROM (SELECT CASE WHEN p.first_character_id = sqlc.arg(source_id)::uuid THEN p.second_character_id ELSE p.first_character_id END AS other, p.kind
      FROM pairings p
      WHERE p.first_character_id = sqlc.arg(source_id)::uuid OR p.second_character_id = sqlc.arg(source_id)::uuid) AS o
WHERE o.other <> sqlc.arg(target_id)::uuid
ON CONFLICT DO NOTHING;

-- name: DeletePairingsFor :exec
DELETE FROM pairings WHERE first_character_id = $1 OR second_character_id = $1;

-- name: MarkCharacterMerged :exec
UPDATE characters SET merged_into = sqlc.arg(target_id)
WHERE id = sqlc.arg(source_id) OR merged_into = sqlc.arg(source_id);

-- name: CountUnreviewedCharacters :one
SELECT COUNT(*) FROM characters ch
JOIN categories c ON c.id = ch.category_id
WHERE ch.status = 'unreviewed' AND ch.merged_into IS NULL AND NOT ch.is_original AND c.kind = 'media'
  AND (sqlc.arg(search)::text = ''
       OR ch.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR ch.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text)
       OR c.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR c.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text));

-- name: ListUnreviewedCharacters :many
SELECT ch.id, ch.name::text AS name, c.id AS category_id, c.name::text AS category_name, ch.created_at,
       COALESCE(u.username, '')::text AS created_by_username,
       (SELECT COUNT(*) FROM fanfic_characters fc WHERE fc.character_id = ch.id)::bigint AS story_count
FROM characters ch
JOIN categories c ON c.id = ch.category_id
LEFT JOIN users u ON u.id = ch.created_by
WHERE ch.status = 'unreviewed' AND ch.merged_into IS NULL AND NOT ch.is_original AND c.kind = 'media'
  AND (sqlc.arg(search)::text = ''
       OR ch.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR ch.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text)
       OR c.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR c.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text))
ORDER BY ch.created_at, ch.id
LIMIT sqlc.arg(row_limit) OFFSET sqlc.arg(row_offset);

-- name: ListSimilarCharacters :many
SELECT src.id AS source_id, s.id, s.name::text AS name
FROM characters src
CROSS JOIN LATERAL (
    SELECT o.id, o.name
    FROM characters o
    WHERE o.category_id = src.category_id AND o.merged_into IS NULL AND NOT o.is_original
      AND o.id <> src.id AND o.name::text % src.name::text
    ORDER BY similarity(o.name::text, src.name::text) DESC, o.name
    LIMIT 3
) s
WHERE src.id = ANY(sqlc.arg(ids)::uuid[]);

-- name: ListLikelyMatches :many
SELECT src.id AS source_id, m.id
FROM characters src
CROSS JOIN LATERAL (
    SELECT o.id, o.name,
           GREATEST(similarity(o.name::text, src.name::text),
                    COALESCE((SELECT MAX(similarity(a.alias::text, src.name::text)) FROM character_aliases a WHERE a.character_id = o.id), 0)) AS score
    FROM characters o
    WHERE o.category_id = sqlc.arg(category_id)::uuid AND o.merged_into IS NULL AND NOT o.is_original
      AND (o.name::text % src.name::text
           OR EXISTS (SELECT 1 FROM character_aliases a WHERE a.character_id = o.id AND a.alias::text % src.name::text))
) m
WHERE src.id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY src.id, m.score DESC, m.name;

-- name: ApproveCharacter :execrows
UPDATE characters SET status = 'reviewed'
WHERE id = $1 AND NOT is_original AND merged_into IS NULL;

-- name: RenameCharacter :execrows
UPDATE characters SET name = sqlc.arg(name)
WHERE id = sqlc.arg(id) AND NOT is_original AND merged_into IS NULL;

-- name: MoveCharacter :execrows
UPDATE characters SET category_id = sqlc.arg(category_id)
WHERE id = sqlc.arg(id) AND NOT is_original AND merged_into IS NULL;

-- name: MakeCharacterCanon :execrows
UPDATE characters
SET is_original = FALSE, owner_id = NULL, status = 'unreviewed', backstory = '', is_open = TRUE, updated_at = NOW()
WHERE id = $1 AND is_original AND category_id IS NOT NULL AND merged_into IS NULL;

-- name: MarkCharacterFanMade :execrows
UPDATE characters SET status = 'reviewed', fan_made = TRUE
WHERE id = $1 AND NOT is_original AND merged_into IS NULL;

-- name: MakeCharacterOriginal :one
UPDATE characters
SET is_original = TRUE, fan_made = FALSE, owner_id = created_by, status = 'reviewed', updated_at = NOW()
WHERE id = $1 AND NOT is_original AND created_by IS NOT NULL AND merged_into IS NULL
RETURNING created_by;

-- name: DeleteCharacter :exec
DELETE FROM characters WHERE id = $1;
