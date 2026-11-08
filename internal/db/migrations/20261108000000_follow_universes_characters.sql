-- +goose Up
CREATE TABLE pairings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    first_character_id UUID NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    second_character_id UUID NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (first_character_id, second_character_id),
    CHECK (first_character_id < second_character_id)
);

CREATE INDEX idx_pairings_second_character_id ON pairings (second_character_id);

ALTER TABLE subscriptions DROP CONSTRAINT subscriptions_target_kind_check;
ALTER TABLE subscriptions ADD CONSTRAINT subscriptions_target_kind_check
    CHECK (target_kind IN ('fanfic', 'user', 'series', 'universe', 'character', 'pairing'));

CREATE TRIGGER categories_forget_subscriptions AFTER DELETE ON categories FOR EACH ROW EXECUTE FUNCTION forget_subscriptions_to('universe');
CREATE TRIGGER characters_forget_subscriptions AFTER DELETE ON characters FOR EACH ROW EXECUTE FUNCTION forget_subscriptions_to('character');
CREATE TRIGGER pairings_forget_subscriptions AFTER DELETE ON pairings FOR EACH ROW EXECUTE FUNCTION forget_subscriptions_to('pairing');

-- +goose Down
DROP TRIGGER pairings_forget_subscriptions ON pairings;
DROP TRIGGER characters_forget_subscriptions ON characters;
DROP TRIGGER categories_forget_subscriptions ON categories;

DELETE FROM subscriptions WHERE target_kind IN ('universe', 'character', 'pairing');
ALTER TABLE subscriptions DROP CONSTRAINT subscriptions_target_kind_check;
ALTER TABLE subscriptions ADD CONSTRAINT subscriptions_target_kind_check CHECK (target_kind IN ('fanfic', 'user', 'series'));

DROP TABLE pairings;
