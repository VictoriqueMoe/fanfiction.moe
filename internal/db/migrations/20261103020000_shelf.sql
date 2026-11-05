-- +goose Up
ALTER TABLE fanfics
    ADD COLUMN kudos_count INTEGER NOT NULL DEFAULT 0 CHECK (kudos_count >= 0),
    ADD COLUMN bookmark_count INTEGER NOT NULL DEFAULT 0 CHECK (bookmark_count >= 0);

CREATE TABLE kudos (
    fanfic_id UUID NOT NULL REFERENCES fanfics(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (fanfic_id, user_id)
);

CREATE INDEX idx_kudos_user_id ON kudos (user_id);

CREATE TABLE bookmarks (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    fanfic_id UUID NOT NULL REFERENCES fanfics(id) ON DELETE CASCADE,
    notes TEXT NOT NULL DEFAULT '' CHECK (char_length(notes) <= 5000),
    is_private BOOLEAN NOT NULL DEFAULT TRUE,
    is_rec BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, fanfic_id),
    CHECK (NOT (is_private AND is_rec))
);

CREATE INDEX idx_bookmarks_fanfic_id ON bookmarks (fanfic_id);
CREATE INDEX idx_bookmarks_user_created ON bookmarks (user_id, created_at DESC);

CREATE TABLE series (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title TEXT NOT NULL CHECK (btrim(title) <> '' AND char_length(title) <= 200),
    summary TEXT NOT NULL DEFAULT '' CHECK (char_length(summary) <= 2000),
    is_complete BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_series_user_id ON series (user_id);

CREATE TABLE series_fanfics (
    series_id UUID NOT NULL REFERENCES series(id) ON DELETE CASCADE,
    fanfic_id UUID NOT NULL REFERENCES fanfics(id) ON DELETE CASCADE,
    position INTEGER NOT NULL CHECK (position >= 1),
    PRIMARY KEY (series_id, fanfic_id),
    UNIQUE (series_id, position) DEFERRABLE INITIALLY DEFERRED
);

CREATE INDEX idx_series_fanfics_fanfic_id ON series_fanfics (fanfic_id);

CREATE TABLE subscriptions (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    target_kind TEXT NOT NULL CHECK (target_kind IN ('fanfic', 'user', 'series')),
    target_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, target_kind, target_id),
    CHECK (NOT (target_kind = 'user' AND target_id = user_id))
);

CREATE INDEX idx_subscriptions_target ON subscriptions (target_kind, target_id);

-- +goose StatementBegin
CREATE FUNCTION kudos_count() RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        UPDATE fanfics SET kudos_count = kudos_count + 1 WHERE id = NEW.fanfic_id;
    ELSE
        UPDATE fanfics SET kudos_count = kudos_count - 1 WHERE id = OLD.fanfic_id;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER kudos_count_update AFTER INSERT OR DELETE ON kudos FOR EACH ROW EXECUTE FUNCTION kudos_count();

-- +goose StatementBegin
CREATE FUNCTION bookmark_count() RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        UPDATE fanfics SET bookmark_count = bookmark_count + 1 WHERE id = NEW.fanfic_id;
    ELSE
        UPDATE fanfics SET bookmark_count = bookmark_count - 1 WHERE id = OLD.fanfic_id;
    END IF;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER bookmark_count_update AFTER INSERT OR DELETE ON bookmarks FOR EACH ROW EXECUTE FUNCTION bookmark_count();

-- +goose StatementBegin
CREATE FUNCTION forget_subscriptions_to() RETURNS TRIGGER AS $$
BEGIN
    DELETE FROM subscriptions WHERE target_kind = TG_ARGV[0] AND target_id = OLD.id;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER fanfics_forget_subscriptions AFTER DELETE ON fanfics FOR EACH ROW EXECUTE FUNCTION forget_subscriptions_to('fanfic');
CREATE TRIGGER series_forget_subscriptions AFTER DELETE ON series FOR EACH ROW EXECUTE FUNCTION forget_subscriptions_to('series');
CREATE TRIGGER users_forget_subscriptions AFTER DELETE ON users FOR EACH ROW EXECUTE FUNCTION forget_subscriptions_to('user');

-- +goose Down
DROP TRIGGER users_forget_subscriptions ON users;
DROP TRIGGER series_forget_subscriptions ON series;
DROP TRIGGER fanfics_forget_subscriptions ON fanfics;
DROP FUNCTION forget_subscriptions_to();
DROP TRIGGER bookmark_count_update ON bookmarks;
DROP FUNCTION bookmark_count();
DROP TRIGGER kudos_count_update ON kudos;
DROP FUNCTION kudos_count();
DROP TABLE subscriptions;
DROP TABLE series_fanfics;
DROP TABLE series;
DROP TABLE bookmarks;
DROP TABLE kudos;
ALTER TABLE fanfics DROP COLUMN bookmark_count, DROP COLUMN kudos_count;
