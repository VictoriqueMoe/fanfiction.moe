-- +goose Up
CREATE TABLE external_titles (
    kind TEXT NOT NULL,
    external_id TEXT NOT NULL CHECK (external_id <> ''),
    media_type TEXT NOT NULL REFERENCES media_types(slug),
    title TEXT NOT NULL,
    title_en TEXT NOT NULL DEFAULT '',
    title_ja TEXT NOT NULL DEFAULT '',
    synonyms TEXT[] NOT NULL DEFAULT '{}',
    popularity INTEGER NOT NULL DEFAULT 0,
    start_year INTEGER,
    airing BOOLEAN NOT NULL DEFAULT FALSE,
    parent_kind TEXT,
    parent_external_id TEXT,
    queued_at TIMESTAMPTZ,
    fetched_at TIMESTAMPTZ,
    category_id UUID REFERENCES categories(id) ON DELETE SET NULL,
    linked BOOLEAN NOT NULL DEFAULT FALSE,
    listed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    search_vector tsvector GENERATED ALWAYS AS (
        to_tsvector('simple_unaccent', title) ||
        to_tsvector('simple_unaccent', title_en) ||
        to_tsvector('simple_unaccent', title_ja)
    ) STORED,
    unspaced_vector tsvector GENERATED ALWAYS AS (unspaced_vector(title, title_en, title_ja)) STORED,
    PRIMARY KEY (kind, external_id),
    CHECK ((parent_kind IS NULL) = (parent_external_id IS NULL))
);

CREATE INDEX idx_external_titles_search_vector ON external_titles USING GIN (search_vector) WITH (fastupdate = off);
CREATE INDEX idx_external_titles_unspaced_vector ON external_titles USING GIN (unspaced_vector) WITH (fastupdate = off);
CREATE INDEX idx_external_titles_title_trgm ON external_titles USING GIN (title gin_trgm_ops) WITH (fastupdate = off);
CREATE INDEX idx_external_titles_display_trgm ON external_titles USING GIN ((COALESCE(NULLIF(title_en, ''), title)) gin_trgm_ops) WITH (fastupdate = off);
CREATE INDEX idx_external_titles_title_lower ON external_titles (media_type, lower(title));
CREATE INDEX idx_external_titles_title_en_lower ON external_titles (media_type, lower(title_en)) WHERE title_en <> '';
CREATE INDEX idx_external_titles_queue ON external_titles (media_type, queued_at) WHERE queued_at IS NOT NULL;
CREATE INDEX idx_external_titles_unfetched ON external_titles (media_type, popularity DESC) WHERE fetched_at IS NULL;
CREATE INDEX idx_external_titles_airing ON external_titles (media_type, fetched_at) WHERE airing;
CREATE INDEX idx_external_titles_category ON external_titles (category_id) WHERE category_id IS NOT NULL;
CREATE INDEX idx_external_titles_unlinked ON external_titles (media_type) WHERE category_id IS NOT NULL AND NOT linked;
CREATE INDEX idx_external_titles_unused ON external_titles (listed_at) WHERE category_id IS NULL;

CREATE TABLE external_title_characters (
    kind TEXT NOT NULL,
    external_id TEXT NOT NULL,
    source TEXT NOT NULL,
    source_id TEXT NOT NULL,
    name TEXT NOT NULL,
    aliases TEXT[] NOT NULL DEFAULT '{}',
    position SMALLINT NOT NULL,
    PRIMARY KEY (kind, external_id, source, source_id),
    FOREIGN KEY (kind, external_id) REFERENCES external_titles(kind, external_id) ON DELETE CASCADE
);

CREATE TABLE external_characters (
    source TEXT NOT NULL,
    source_id TEXT NOT NULL,
    character_id UUID NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    PRIMARY KEY (source, source_id)
);

CREATE INDEX idx_external_characters_character_id ON external_characters (character_id);

CREATE TABLE external_title_waiters (
    kind TEXT NOT NULL,
    external_id TEXT NOT NULL,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (kind, external_id, user_id),
    FOREIGN KEY (kind, external_id) REFERENCES external_titles(kind, external_id) ON DELETE CASCADE
);

CREATE INDEX idx_external_title_waiters_user_id ON external_title_waiters (user_id);

CREATE TABLE import_held_characters (
    fanfic_id UUID NOT NULL REFERENCES fanfics(id) ON DELETE CASCADE,
    category_id UUID NOT NULL REFERENCES categories(id) ON DELETE CASCADE,
    name TEXT NOT NULL CHECK (name <> ''),
    pairing_group SMALLINT CHECK (pairing_group IN (0, 1)),
    PRIMARY KEY (fanfic_id, name)
);

CREATE INDEX idx_import_held_characters_category_id ON import_held_characters (category_id);

CREATE TABLE external_sync (
    media_type TEXT PRIMARY KEY REFERENCES media_types(slug),
    next_page INTEGER NOT NULL DEFAULT 1 CHECK (next_page > 0),
    pages_done BOOLEAN NOT NULL DEFAULT FALSE,
    paused_until TIMESTAMPTZ,
    filled_at TIMESTAMPTZ
);

-- +goose Down
DROP TABLE external_sync;
DROP TABLE import_held_characters;
DROP TABLE external_title_waiters;
DROP TABLE external_characters;
DROP TABLE external_title_characters;
DROP TABLE external_titles;
