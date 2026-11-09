-- +goose Up
ALTER TABLE subscriptions DROP CONSTRAINT subscriptions_target_kind_check;
ALTER TABLE subscriptions ADD CONSTRAINT subscriptions_target_kind_check
    CHECK (target_kind IN ('fanfic', 'user', 'series', 'universe', 'fandom', 'character', 'pairing'));

CREATE TRIGGER categories_forget_fandom_subscriptions AFTER DELETE ON categories FOR EACH ROW EXECUTE FUNCTION forget_subscriptions_to('fandom');

ALTER TABLE categories ADD COLUMN follower_count INTEGER NOT NULL DEFAULT 0 CHECK (follower_count >= 0);

UPDATE categories c
SET follower_count = counted.followers
FROM (
    SELECT target_id, COUNT(*)::int AS followers
    FROM subscriptions
    WHERE target_kind = 'universe'
    GROUP BY target_id
) counted
WHERE c.id = counted.target_id;

-- +goose StatementBegin
CREATE FUNCTION subscriptions_count_category_followers() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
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

CREATE TRIGGER subscriptions_category_followers_added
    AFTER INSERT ON subscriptions
    REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION subscriptions_count_category_followers('1');

CREATE TRIGGER subscriptions_category_followers_removed
    AFTER DELETE ON subscriptions
    REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION subscriptions_count_category_followers('-1');

CREATE INDEX idx_categories_media_followers ON categories (media_type, follower_count DESC, name)
    WHERE kind = 'media' AND merged_into IS NULL;
CREATE INDEX idx_categories_media_letter_followers ON categories (media_type, first_letter, follower_count DESC, name)
    WHERE kind = 'media' AND merged_into IS NULL;

-- +goose Down
DROP INDEX idx_categories_media_letter_followers;
DROP INDEX idx_categories_media_followers;

DROP TRIGGER subscriptions_category_followers_removed ON subscriptions;
DROP TRIGGER subscriptions_category_followers_added ON subscriptions;
DROP FUNCTION subscriptions_count_category_followers();

ALTER TABLE categories DROP COLUMN follower_count;

DROP TRIGGER categories_forget_fandom_subscriptions ON categories;

DELETE FROM subscriptions WHERE target_kind = 'fandom';
ALTER TABLE subscriptions DROP CONSTRAINT subscriptions_target_kind_check;
ALTER TABLE subscriptions ADD CONSTRAINT subscriptions_target_kind_check
    CHECK (target_kind IN ('fanfic', 'user', 'series', 'universe', 'character', 'pairing'));
