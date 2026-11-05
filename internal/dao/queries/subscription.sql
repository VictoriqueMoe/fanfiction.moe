-- name: Subscribe :exec
INSERT INTO subscriptions (user_id, target_kind, target_id) VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;

-- name: Unsubscribe :execrows
DELETE FROM subscriptions WHERE user_id = $1 AND target_kind = $2 AND target_id = $3;

-- name: IsSubscribed :one
SELECT EXISTS (SELECT 1 FROM subscriptions WHERE user_id = $1 AND target_kind = $2 AND target_id = $3);

-- name: ListSubscriberIDs :many
SELECT user_id FROM subscriptions WHERE target_kind = $1 AND target_id = $2;

-- name: ListUserSubscriptions :many
SELECT target_kind, target_id, created_at FROM subscriptions
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: DeleteSubscriptionsBetween :exec
DELETE FROM subscriptions s
WHERE (s.user_id = sqlc.arg(first_id) AND (
        (s.target_kind = 'user' AND s.target_id = sqlc.arg(second_id))
        OR (s.target_kind = 'fanfic' AND s.target_id IN (SELECT f.id FROM fanfics f WHERE f.user_id = sqlc.arg(second_id)))
        OR (s.target_kind = 'series' AND s.target_id IN (SELECT se.id FROM series se WHERE se.user_id = sqlc.arg(second_id)))
    ))
   OR (s.user_id = sqlc.arg(second_id) AND (
        (s.target_kind = 'user' AND s.target_id = sqlc.arg(first_id))
        OR (s.target_kind = 'fanfic' AND s.target_id IN (SELECT f.id FROM fanfics f WHERE f.user_id = sqlc.arg(first_id)))
        OR (s.target_kind = 'series' AND s.target_id IN (SELECT se.id FROM series se WHERE se.user_id = sqlc.arg(first_id)))
    ));
