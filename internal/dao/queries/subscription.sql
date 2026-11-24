-- name: Subscribe :exec
INSERT INTO subscriptions (user_id, target_kind, target_id) VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;

-- name: Unsubscribe :execrows
DELETE FROM subscriptions WHERE user_id = $1 AND target_kind = $2 AND target_id = $3;

-- name: IsSubscribed :one
SELECT EXISTS (SELECT 1 FROM subscriptions WHERE user_id = $1 AND target_kind = $2 AND target_id = $3);

-- name: ListSubscriberIDs :many
SELECT s.user_id FROM subscriptions s
JOIN users u ON u.id = s.user_id
WHERE s.target_kind = sqlc.arg(target_kind) AND s.target_id = sqlc.arg(target_id)
  AND (sqlc.arg(story_language)::text = '' OR cardinality(u.story_languages) = 0 OR sqlc.arg(story_language)::text = ANY(u.story_languages));

-- name: ListUserSubscriptions :many
SELECT target_kind, target_id, created_at FROM subscriptions
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: ListUserSubscriptionsOfKind :many
SELECT s.target_id, s.created_at,
       COALESCE(f.title, se.title, NULLIF(u.display_name, ''), u.username, c.name::text, ch.name::text,
                a.name::text || CASE WHEN p.kind = 'platonic' THEN ' & ' ELSE ' × ' END || b.name::text)::text AS title,
       COALESCE(u.username, '')::text AS username,
       COUNT(*) OVER ()::int AS total
FROM subscriptions s
LEFT JOIN fanfics f ON s.target_kind = 'fanfic' AND f.id = s.target_id
    AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, s.user_id, TRUE, sqlc.arg(blocked)::uuid[])
    AND reader_sees_story(f.user_id, f.rating, f.language, s.user_id, sqlc.arg(hides_mature)::boolean, sqlc.arg(languages)::text[])
LEFT JOIN series se ON s.target_kind = 'series' AND se.id = s.target_id
LEFT JOIN users u ON s.target_kind = 'user' AND u.id = s.target_id
LEFT JOIN categories c ON c.id = s.target_id AND ((s.target_kind = 'universe' AND c.kind = 'universe') OR (s.target_kind = 'fandom' AND c.kind = 'media' AND c.merged_into IS NULL))
LEFT JOIN characters ch ON s.target_kind = 'character' AND ch.id = s.target_id AND ch.merged_into IS NULL
LEFT JOIN pairings p ON s.target_kind = 'pairing' AND p.id = s.target_id
LEFT JOIN characters a ON a.id = p.first_character_id
LEFT JOIN characters b ON b.id = p.second_character_id
WHERE s.user_id = sqlc.arg(user_id) AND s.target_kind = sqlc.arg(target_kind)::text
  AND COALESCE(f.id, se.id, u.id, c.id, ch.id, p.id) IS NOT NULL
  AND (sqlc.arg(search)::text = ''
       OR COALESCE(f.search_vector, se.search_vector, u.search_vector, c.search_vector, ch.search_vector, a.search_vector || b.search_vector)
          @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR COALESCE(f.unspaced_vector, se.unspaced_vector, u.unspaced_vector, c.unspaced_vector, ch.unspaced_vector, a.unspaced_vector || b.unspaced_vector)
          @@ unspaced_query(sqlc.arg(search)::text))
ORDER BY s.created_at DESC, s.target_id
LIMIT sqlc.arg(row_limit)::int OFFSET sqlc.arg(row_offset)::int;

-- name: CountUserSubscriptionsByKind :many
SELECT s.target_kind,
       COUNT(*) FILTER (WHERE f.id IS NULL
                        OR reader_sees_story(f.user_id, f.rating, f.language, s.user_id, sqlc.arg(hides_mature)::boolean, sqlc.arg(languages)::text[]))::int AS total
FROM subscriptions s
LEFT JOIN fanfics f ON s.target_kind = 'fanfic' AND f.id = s.target_id
    AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, s.user_id, TRUE, sqlc.arg(blocked)::uuid[])
LEFT JOIN series se ON s.target_kind = 'series' AND se.id = s.target_id
LEFT JOIN users u ON s.target_kind = 'user' AND u.id = s.target_id
LEFT JOIN categories c ON c.id = s.target_id AND ((s.target_kind = 'universe' AND c.kind = 'universe') OR (s.target_kind = 'fandom' AND c.kind = 'media' AND c.merged_into IS NULL))
LEFT JOIN characters ch ON s.target_kind = 'character' AND ch.id = s.target_id AND ch.merged_into IS NULL
LEFT JOIN pairings p ON s.target_kind = 'pairing' AND p.id = s.target_id
WHERE s.user_id = sqlc.arg(user_id)
  AND COALESCE(f.id, se.id, u.id, c.id, ch.id, p.id) IS NOT NULL
GROUP BY s.target_kind;

-- name: CountHiddenFollowedStories :one
SELECT COUNT(*)::int
FROM subscriptions s
JOIN fanfics f ON f.id = s.target_id
WHERE s.user_id = sqlc.arg(user_id) AND s.target_kind = 'fanfic'
  AND story_reachable(f.user_id, f.status, f.visibility, f.author_hidden, s.user_id, TRUE, sqlc.arg(blocked)::uuid[])
  AND NOT reader_sees_story(f.user_id, f.rating, f.language, s.user_id, sqlc.arg(hides_mature)::boolean, sqlc.arg(languages)::text[])
  AND (sqlc.arg(search)::text = ''
       OR f.search_vector @@ list_search_query(sqlc.arg(search)::text, sqlc.arg(search_prefix)::text)
       OR f.unspaced_vector @@ unspaced_query(sqlc.arg(search)::text));

-- name: ListSubscribedTargets :many
SELECT target_id FROM subscriptions
WHERE user_id = sqlc.arg(user_id) AND target_kind = sqlc.arg(target_kind)::text AND target_id = ANY(sqlc.arg(target_ids)::uuid[]);

-- name: DeleteSubscriptionsBetween :exec
DELETE FROM subscriptions s
WHERE (s.user_id = sqlc.arg(first_id) AND (
        (s.target_kind = 'user' AND s.target_id = sqlc.arg(second_id))
        OR (s.target_kind = 'fanfic' AND s.target_id IN (SELECT f.id FROM fanfics f WHERE f.user_id = sqlc.arg(second_id)))
        OR (s.target_kind = 'series' AND s.target_id IN (SELECT se.id FROM series se WHERE se.user_id = sqlc.arg(second_id)))
        OR (s.target_kind = 'universe' AND s.target_id IN (SELECT c.id FROM categories c JOIN universes un ON un.id = c.universe_id WHERE un.owner_id = sqlc.arg(second_id)))
        OR (s.target_kind = 'character' AND s.target_id IN (SELECT ch.id FROM characters ch WHERE ch.owner_id = sqlc.arg(second_id)))
        OR (s.target_kind = 'pairing' AND s.target_id IN (
            SELECT p.id FROM pairings p JOIN characters a ON a.id = p.first_character_id JOIN characters b ON b.id = p.second_character_id
            WHERE a.owner_id = sqlc.arg(second_id) OR b.owner_id = sqlc.arg(second_id)))
    ))
   OR (s.user_id = sqlc.arg(second_id) AND (
        (s.target_kind = 'user' AND s.target_id = sqlc.arg(first_id))
        OR (s.target_kind = 'fanfic' AND s.target_id IN (SELECT f.id FROM fanfics f WHERE f.user_id = sqlc.arg(first_id)))
        OR (s.target_kind = 'series' AND s.target_id IN (SELECT se.id FROM series se WHERE se.user_id = sqlc.arg(first_id)))
        OR (s.target_kind = 'universe' AND s.target_id IN (SELECT c.id FROM categories c JOIN universes un ON un.id = c.universe_id WHERE un.owner_id = sqlc.arg(first_id)))
        OR (s.target_kind = 'character' AND s.target_id IN (SELECT ch.id FROM characters ch WHERE ch.owner_id = sqlc.arg(first_id)))
        OR (s.target_kind = 'pairing' AND s.target_id IN (
            SELECT p.id FROM pairings p JOIN characters a ON a.id = p.first_character_id JOIN characters b ON b.id = p.second_character_id
            WHERE a.owner_id = sqlc.arg(first_id) OR b.owner_id = sqlc.arg(first_id)))
    ));

-- name: MoveFandomSubscriptions :exec
INSERT INTO subscriptions (user_id, target_kind, target_id, created_at)
SELECT s.user_id, 'fandom', sqlc.arg(target_id)::uuid, s.created_at
FROM subscriptions s
WHERE s.target_kind = 'fandom' AND s.target_id = sqlc.arg(source_id)::uuid
ON CONFLICT DO NOTHING;

-- name: DeleteFandomSubscriptions :exec
DELETE FROM subscriptions WHERE target_kind = 'fandom' AND target_id = $1;

-- name: DeleteUniverseSubscriptions :exec
DELETE FROM subscriptions WHERE target_kind = 'universe' AND target_id = $1;

-- name: MoveCharacterSubscriptions :exec
INSERT INTO subscriptions (user_id, target_kind, target_id, created_at)
SELECT s.user_id, 'character', sqlc.arg(target_id)::uuid, s.created_at
FROM subscriptions s
WHERE s.target_kind = 'character' AND s.target_id = sqlc.arg(source_id)::uuid
ON CONFLICT DO NOTHING;

-- name: DeleteCharacterSubscriptions :exec
DELETE FROM subscriptions WHERE target_kind = 'character' AND target_id = $1;

-- name: DeleteCharacterPairingSubscriptions :exec
DELETE FROM subscriptions s
USING pairings p
WHERE s.target_kind = 'pairing' AND s.target_id = p.id
  AND (p.first_character_id = sqlc.arg(character_id)::uuid OR p.second_character_id = sqlc.arg(character_id)::uuid);

-- name: MovePairingSubscriptions :exec
INSERT INTO subscriptions (user_id, target_kind, target_id, created_at)
SELECT s.user_id, 'pairing', moved.id, s.created_at
FROM subscriptions s
JOIN pairings old ON s.target_kind = 'pairing' AND s.target_id = old.id
                 AND (old.first_character_id = sqlc.arg(source_id)::uuid OR old.second_character_id = sqlc.arg(source_id)::uuid)
JOIN pairings moved
  ON moved.first_character_id = LEAST(CASE WHEN old.first_character_id = sqlc.arg(source_id)::uuid THEN old.second_character_id ELSE old.first_character_id END, sqlc.arg(target_id)::uuid)
 AND moved.second_character_id = GREATEST(CASE WHEN old.first_character_id = sqlc.arg(source_id)::uuid THEN old.second_character_id ELSE old.first_character_id END, sqlc.arg(target_id)::uuid)
 AND moved.kind = old.kind
ON CONFLICT DO NOTHING;

