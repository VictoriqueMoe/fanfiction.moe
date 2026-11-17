-- +goose Up
CREATE TABLE user_follower_counts (
    user_id UUID PRIMARY KEY,
    follower_count INTEGER NOT NULL
);

INSERT INTO user_follower_counts (user_id, follower_count)
SELECT target_id, COUNT(*) FROM subscriptions WHERE target_kind = 'user' GROUP BY target_id;

-- +goose StatementBegin
CREATE FUNCTION subscriptions_count_user_followers() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    INSERT INTO user_follower_counts AS t (user_id, follower_count)
    SELECT changed.target_id, direction * COUNT(*)::int
    FROM changed
    WHERE changed.target_kind = 'user'
    GROUP BY changed.target_id
    ORDER BY changed.target_id
    ON CONFLICT (user_id) DO UPDATE SET follower_count = t.follower_count + EXCLUDED.follower_count;

    IF direction < 0 THEN
        DELETE FROM user_follower_counts t
        WHERE t.follower_count <= 0
          AND t.user_id IN (SELECT changed.target_id FROM changed WHERE changed.target_kind = 'user');
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER subscriptions_user_followers_added
    AFTER INSERT ON subscriptions
    REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION subscriptions_count_user_followers('1');

CREATE TRIGGER subscriptions_user_followers_removed
    AFTER DELETE ON subscriptions
    REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION subscriptions_count_user_followers('-1');

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION subscriptions_count_category_followers() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    PERFORM 1 FROM categories c
    WHERE c.id IN (SELECT changed.target_id FROM changed WHERE changed.target_kind = 'fandom')
    ORDER BY c.id FOR NO KEY UPDATE;

    UPDATE categories c
    SET follower_count = c.follower_count + direction * counted.followers
    FROM (
        SELECT target_id, COUNT(*)::int AS followers
        FROM changed
        WHERE target_kind = 'fandom'
        GROUP BY target_id
    ) counted
    WHERE c.id = counted.target_id;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

UPDATE categories SET follower_count = 0 WHERE kind = 'universe' AND follower_count <> 0;

-- +goose Down
UPDATE categories c
SET follower_count = counted.followers
FROM (
    SELECT target_id, COUNT(*)::int AS followers FROM subscriptions WHERE target_kind = 'universe' GROUP BY target_id
) counted
WHERE c.id = counted.target_id;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION subscriptions_count_category_followers() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    PERFORM 1 FROM categories c
    WHERE c.id IN (SELECT changed.target_id FROM changed WHERE changed.target_kind IN ('universe', 'fandom'))
    ORDER BY c.id FOR NO KEY UPDATE;

    UPDATE categories c
    SET follower_count = c.follower_count + direction * counted.followers
    FROM (
        SELECT target_id, COUNT(*)::int AS followers
        FROM changed
        WHERE target_kind IN ('universe', 'fandom')
        GROUP BY target_id
    ) counted
    WHERE c.id = counted.target_id;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER subscriptions_user_followers_removed ON subscriptions;
DROP TRIGGER subscriptions_user_followers_added ON subscriptions;
DROP FUNCTION subscriptions_count_user_followers();
DROP TABLE user_follower_counts;
