-- +goose Up
ALTER TABLE fanfics ADD COLUMN author_hidden BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose StatementBegin
CREATE FUNCTION story_reachable(author UUID, status TEXT, visibility TEXT, author_hidden BOOLEAN, reader UUID, own_drafts BOOLEAN, blocked UUID[]) RETURNS BOOLEAN AS $$
    SELECT (status <> 'draft' OR (own_drafts AND author = reader))
       AND (reader <> '00000000-0000-0000-0000-000000000000'::uuid OR visibility = 'public')
       AND (NOT author_hidden OR author = reader)
       AND (author = reader OR author <> ALL(blocked))
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION story_tally(status TEXT, author_hidden BOOLEAN, rating TEXT, visibility TEXT, direction INTEGER)
RETURNS TABLE (story_count INTEGER, public_story_count INTEGER, mature_story_count INTEGER,
               mature_public_story_count INTEGER, not_rated_story_count INTEGER, not_rated_public_story_count INTEGER) AS $$
    SELECT direction * (rating IN ('general', 'teen'))::int,
           direction * (rating IN ('general', 'teen') AND visibility = 'public')::int,
           direction * (rating IN ('mature', 'explicit'))::int,
           direction * (rating IN ('mature', 'explicit') AND visibility = 'public')::int,
           direction * (rating = 'not_rated')::int,
           direction * (rating = 'not_rated' AND visibility = 'public')::int
    WHERE status <> 'draft' AND NOT author_hidden
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION stories_reachable(reader UUID, story_count BIGINT, public_story_count BIGINT, mature_story_count BIGINT,
                                  mature_public_story_count BIGINT, not_rated_story_count BIGINT, not_rated_public_story_count BIGINT) RETURNS BIGINT AS $$
    SELECT CASE WHEN reader = '00000000-0000-0000-0000-000000000000'::uuid
                THEN public_story_count + mature_public_story_count + not_rated_public_story_count
                ELSE story_count + mature_story_count + not_rated_story_count
           END
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION stories_shown(language TEXT, reader UUID, hides_mature BOOLEAN, languages TEXT[], story_count BIGINT, public_story_count BIGINT,
                              mature_story_count BIGINT, mature_public_story_count BIGINT, not_rated_story_count BIGINT,
                              not_rated_public_story_count BIGINT) RETURNS BIGINT AS $$
    SELECT CASE WHEN cardinality(languages) > 0 AND NOT COALESCE(language = ANY(languages), FALSE) THEN 0
                WHEN reader = '00000000-0000-0000-0000-000000000000'::uuid THEN public_story_count
                WHEN hides_mature THEN story_count + not_rated_story_count
                ELSE story_count + mature_story_count + not_rated_story_count
           END
$$ LANGUAGE sql IMMUTABLE PARALLEL SAFE;
-- +goose StatementEnd

DROP FUNCTION category_stories(UUID, UUID, BOOLEAN, TEXT[]);

-- +goose StatementBegin
CREATE FUNCTION category_stories(category UUID, reader UUID, hides_mature BOOLEAN, languages TEXT[], blocked UUID[])
RETURNS TABLE (shown BIGINT, hidden BIGINT) AS $$
    SELECT counted.shown - gone.shown, (counted.everything - gone.everything) - (counted.shown - gone.shown)
    FROM (
        SELECT public.stories_reachable(reader, c.story_count, c.public_story_count, c.mature_story_count,
                                        c.mature_public_story_count, c.not_rated_story_count, c.not_rated_public_story_count) AS everything,
               CASE WHEN cardinality(languages) = 0
                    THEN public.stories_shown(NULL, reader, hides_mature, languages, c.story_count, c.public_story_count,
                                              c.mature_story_count, c.mature_public_story_count, c.not_rated_story_count,
                                              c.not_rated_public_story_count)
                    ELSE (SELECT COALESCE(SUM(public.stories_shown(l.language, reader, hides_mature, languages, l.story_count,
                                                                   l.public_story_count, l.mature_story_count, l.mature_public_story_count,
                                                                   l.not_rated_story_count, l.not_rated_public_story_count)), 0)
                          FROM public.category_language_counts l
                          WHERE l.category_id = c.id AND l.language = ANY(languages))
               END AS shown
        FROM public.categories c
        WHERE c.id = category
    ) counted
    CROSS JOIN (
        SELECT COALESCE(SUM(public.stories_shown(f.language, reader, hides_mature, languages, t.story_count, t.public_story_count,
                                                 t.mature_story_count, t.mature_public_story_count, t.not_rated_story_count,
                                                 t.not_rated_public_story_count)), 0) AS shown,
               COALESCE(SUM(public.stories_reachable(reader, t.story_count, t.public_story_count, t.mature_story_count,
                                                     t.mature_public_story_count, t.not_rated_story_count, t.not_rated_public_story_count)), 0) AS everything
        FROM public.fanfics f
        JOIN public.fanfic_categories fc ON fc.fanfic_id = f.id AND fc.category_id = category
        CROSS JOIN LATERAL public.story_tally(f.status, f.author_hidden, f.rating, f.visibility, 1) t
        WHERE cardinality(blocked) > 0 AND f.user_id = ANY(blocked)
    ) gone
$$ LANGUAGE sql STABLE PARALLEL SAFE;
-- +goose StatementEnd

CREATE TABLE catalogue_story_counts (
    scope TEXT NOT NULL,
    language TEXT NOT NULL REFERENCES languages(code),
    story_count INTEGER NOT NULL DEFAULT 0,
    public_story_count INTEGER NOT NULL DEFAULT 0,
    mature_story_count INTEGER NOT NULL DEFAULT 0,
    mature_public_story_count INTEGER NOT NULL DEFAULT 0,
    not_rated_story_count INTEGER NOT NULL DEFAULT 0,
    not_rated_public_story_count INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (scope, language)
);

INSERT INTO catalogue_story_counts (scope, language, story_count, public_story_count, mature_story_count,
                                    mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
SELECT scope, f.language, SUM(t.story_count), SUM(t.public_story_count), SUM(t.mature_story_count),
       SUM(t.mature_public_story_count), SUM(t.not_rated_story_count), SUM(t.not_rated_public_story_count)
FROM fanfics f
CROSS JOIN LATERAL unnest(f.catalogue_scopes) AS scope
CROSS JOIN LATERAL story_tally(f.status, f.author_hidden, f.rating, f.visibility, 1) t
GROUP BY scope, f.language;

-- +goose StatementBegin
CREATE FUNCTION catalogue_stories(catalogue_scope TEXT, reader UUID, hides_mature BOOLEAN, languages TEXT[], blocked UUID[])
RETURNS TABLE (shown BIGINT, hidden BIGINT) AS $$
    SELECT counted.shown - gone.shown, (counted.everything - gone.everything) - (counted.shown - gone.shown)
    FROM (
        SELECT COALESCE(SUM(public.stories_reachable(reader, t.story_count, t.public_story_count, t.mature_story_count,
                                                     t.mature_public_story_count, t.not_rated_story_count, t.not_rated_public_story_count)), 0) AS everything,
               COALESCE(SUM(public.stories_shown(t.language, reader, hides_mature, languages, t.story_count, t.public_story_count,
                                                 t.mature_story_count, t.mature_public_story_count, t.not_rated_story_count,
                                                 t.not_rated_public_story_count)), 0) AS shown
        FROM public.catalogue_story_counts t
        WHERE t.scope = catalogue_scope
    ) counted
    CROSS JOIN (
        SELECT COALESCE(SUM(public.stories_shown(f.language, reader, hides_mature, languages, t.story_count, t.public_story_count,
                                                 t.mature_story_count, t.mature_public_story_count, t.not_rated_story_count,
                                                 t.not_rated_public_story_count)), 0) AS shown,
               COALESCE(SUM(public.stories_reachable(reader, t.story_count, t.public_story_count, t.mature_story_count,
                                                     t.mature_public_story_count, t.not_rated_story_count, t.not_rated_public_story_count)), 0) AS everything
        FROM public.fanfics f
        CROSS JOIN LATERAL public.story_tally(f.status, f.author_hidden, f.rating, f.visibility, 1) t
        WHERE cardinality(blocked) > 0 AND f.user_id = ANY(blocked) AND catalogue_scope = ANY(f.catalogue_scopes)
    ) gone
$$ LANGUAGE sql STABLE PARALLEL SAFE;
-- +goose StatementEnd

CREATE TABLE tag_language_counts (
    tag_id UUID NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    language TEXT NOT NULL REFERENCES languages(code),
    story_count INTEGER NOT NULL DEFAULT 0,
    public_story_count INTEGER NOT NULL DEFAULT 0,
    mature_story_count INTEGER NOT NULL DEFAULT 0,
    mature_public_story_count INTEGER NOT NULL DEFAULT 0,
    not_rated_story_count INTEGER NOT NULL DEFAULT 0,
    not_rated_public_story_count INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (tag_id, language)
);

INSERT INTO tag_language_counts (tag_id, language, story_count, public_story_count, mature_story_count,
                                 mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
SELECT ft.tag_id, f.language, SUM(t.story_count), SUM(t.public_story_count), SUM(t.mature_story_count),
       SUM(t.mature_public_story_count), SUM(t.not_rated_story_count), SUM(t.not_rated_public_story_count)
FROM fanfic_tags ft
JOIN fanfics f ON f.id = ft.fanfic_id
CROSS JOIN LATERAL story_tally(f.status, f.author_hidden, f.rating, f.visibility, 1) t
GROUP BY ft.tag_id, f.language;

CREATE TABLE character_pairing_language_counts (
    character_id UUID NOT NULL,
    partner_id UUID NOT NULL,
    kind TEXT NOT NULL,
    language TEXT NOT NULL REFERENCES languages(code),
    story_count INTEGER NOT NULL DEFAULT 0,
    public_story_count INTEGER NOT NULL DEFAULT 0,
    mature_story_count INTEGER NOT NULL DEFAULT 0,
    mature_public_story_count INTEGER NOT NULL DEFAULT 0,
    not_rated_story_count INTEGER NOT NULL DEFAULT 0,
    not_rated_public_story_count INTEGER NOT NULL DEFAULT 0,
    PRIMARY KEY (character_id, partner_id, kind, language)
);

INSERT INTO character_pairing_language_counts (character_id, partner_id, kind, language, story_count, public_story_count,
                                               mature_story_count, mature_public_story_count, not_rated_story_count,
                                               not_rated_public_story_count)
SELECT split_part(pairing, ':', 1)::uuid, split_part(pairing, ':', 2)::uuid, split_part(pairing, ':', 3), f.language,
       SUM(t.story_count), SUM(t.public_story_count), SUM(t.mature_story_count),
       SUM(t.mature_public_story_count), SUM(t.not_rated_story_count), SUM(t.not_rated_public_story_count)
FROM fanfics f
CROSS JOIN LATERAL unnest(f.pairing_keys) AS pairing
CROSS JOIN LATERAL story_tally(f.status, f.author_hidden, f.rating, f.visibility, 1) t
GROUP BY pairing, f.language;

-- +goose StatementBegin
CREATE FUNCTION tag_stories(tag UUID, reader UUID, hides_mature BOOLEAN, languages TEXT[], blocked UUID[])
RETURNS TABLE (shown BIGINT, hidden BIGINT) AS $$
    SELECT counted.shown - gone.shown, (counted.everything - gone.everything) - (counted.shown - gone.shown)
    FROM (
        SELECT COALESCE(SUM(public.stories_reachable(reader, l.story_count, l.public_story_count, l.mature_story_count,
                                                     l.mature_public_story_count, l.not_rated_story_count, l.not_rated_public_story_count)), 0) AS everything,
               COALESCE(SUM(public.stories_shown(l.language, reader, hides_mature, languages, l.story_count, l.public_story_count,
                                                 l.mature_story_count, l.mature_public_story_count, l.not_rated_story_count,
                                                 l.not_rated_public_story_count)), 0) AS shown
        FROM public.tag_language_counts l
        WHERE l.tag_id = tag
    ) counted
    CROSS JOIN (
        SELECT COALESCE(SUM(public.stories_shown(f.language, reader, hides_mature, languages, t.story_count, t.public_story_count,
                                                 t.mature_story_count, t.mature_public_story_count, t.not_rated_story_count,
                                                 t.not_rated_public_story_count)), 0) AS shown,
               COALESCE(SUM(public.stories_reachable(reader, t.story_count, t.public_story_count, t.mature_story_count,
                                                     t.mature_public_story_count, t.not_rated_story_count, t.not_rated_public_story_count)), 0) AS everything
        FROM public.fanfics f
        JOIN public.fanfic_tags ft ON ft.fanfic_id = f.id AND ft.tag_id = tag
        CROSS JOIN LATERAL public.story_tally(f.status, f.author_hidden, f.rating, f.visibility, 1) t
        WHERE cardinality(blocked) > 0 AND f.user_id = ANY(blocked)
    ) gone
$$ LANGUAGE sql STABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION character_pairing_stories(of_character UUID, reader UUID, hides_mature BOOLEAN, languages TEXT[], blocked UUID[])
RETURNS TABLE (partner_id UUID, kind TEXT, shown BIGINT, hidden BIGINT) AS $$
    SELECT counted.partner_id, counted.kind,
           counted.shown - COALESCE(gone.shown, 0),
           (counted.everything - COALESCE(gone.everything, 0)) - (counted.shown - COALESCE(gone.shown, 0))
    FROM (
        SELECT pc.partner_id, pc.kind,
               SUM(public.stories_shown(pc.language, reader, hides_mature, languages, pc.story_count, pc.public_story_count,
                                        pc.mature_story_count, pc.mature_public_story_count, pc.not_rated_story_count,
                                        pc.not_rated_public_story_count)) AS shown,
               SUM(public.stories_reachable(reader, pc.story_count, pc.public_story_count, pc.mature_story_count,
                                            pc.mature_public_story_count, pc.not_rated_story_count, pc.not_rated_public_story_count)) AS everything
        FROM public.character_pairing_language_counts pc
        WHERE pc.character_id = of_character
        GROUP BY pc.partner_id, pc.kind
    ) counted
    LEFT JOIN (
        SELECT split_part(pairing, ':', 2)::uuid AS partner_id, split_part(pairing, ':', 3) AS kind,
               SUM(public.stories_shown(f.language, reader, hides_mature, languages, t.story_count, t.public_story_count,
                                        t.mature_story_count, t.mature_public_story_count, t.not_rated_story_count,
                                        t.not_rated_public_story_count)) AS shown,
               SUM(public.stories_reachable(reader, t.story_count, t.public_story_count, t.mature_story_count,
                                            t.mature_public_story_count, t.not_rated_story_count, t.not_rated_public_story_count)) AS everything
        FROM public.fanfics f
        CROSS JOIN LATERAL unnest(f.pairing_keys) AS pairing
        CROSS JOIN LATERAL public.story_tally(f.status, f.author_hidden, f.rating, f.visibility, 1) t
        WHERE cardinality(blocked) > 0 AND f.user_id = ANY(blocked) AND split_part(pairing, ':', 1) = of_character::text
        GROUP BY 1, 2
    ) gone ON gone.partner_id = counted.partner_id AND gone.kind = counted.kind
$$ LANGUAGE sql STABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION fanfics_take_author_standing() RETURNS TRIGGER AS $$
BEGIN
    NEW.author_hidden := EXISTS (SELECT 1 FROM users u WHERE u.id = NEW.user_id AND u.banned_at IS NOT NULL);

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER fanfics_take_author_standing
    BEFORE INSERT OR UPDATE OF user_id ON fanfics
    FOR EACH ROW EXECUTE FUNCTION fanfics_take_author_standing();

-- +goose StatementBegin
CREATE FUNCTION users_hide_stories() RETURNS TRIGGER AS $$
BEGIN
    UPDATE fanfics f
    SET author_hidden = NEW.banned_at IS NOT NULL
    WHERE f.user_id = NEW.id AND f.author_hidden IS DISTINCT FROM (NEW.banned_at IS NOT NULL);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER users_hide_stories
    AFTER UPDATE OF banned_at ON users
    FOR EACH ROW
    WHEN ((OLD.banned_at IS NULL) IS DISTINCT FROM (NEW.banned_at IS NULL))
    EXECUTE FUNCTION users_hide_stories();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_count() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    PERFORM 1 FROM categories c WHERE c.id IN (SELECT changed.category_id FROM changed) ORDER BY c.id FOR NO KEY UPDATE;

    UPDATE categories c
    SET story_count = c.story_count + direction * counted.stories,
        public_story_count = c.public_story_count + direction * counted.public_stories,
        mature_story_count = c.mature_story_count + direction * counted.mature_stories,
        mature_public_story_count = c.mature_public_story_count + direction * counted.mature_public_stories,
        not_rated_story_count = c.not_rated_story_count + direction * counted.not_rated_stories,
        not_rated_public_story_count = c.not_rated_public_story_count + direction * counted.not_rated_public_stories
    FROM (
        SELECT x.category_id,
               COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen'))::int AS stories,
               COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public')::int AS public_stories,
               COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit'))::int AS mature_stories,
               COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public')::int AS mature_public_stories,
               COUNT(*) FILTER (WHERE f.rating = 'not_rated')::int AS not_rated_stories,
               COUNT(*) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public')::int AS not_rated_public_stories
        FROM changed x
        JOIN fanfics f ON f.id = x.fanfic_id
        WHERE f.status <> 'draft' AND NOT f.author_hidden
        GROUP BY x.category_id
    ) counted
    WHERE c.id = counted.category_id;

    INSERT INTO category_language_counts AS l (category_id, language, story_count, public_story_count, mature_story_count,
                                               mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
    SELECT x.category_id, f.language,
           direction * COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen')),
           direction * COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public'),
           direction * COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit')),
           direction * COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public'),
           direction * COUNT(*) FILTER (WHERE f.rating = 'not_rated'),
           direction * COUNT(*) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public')
    FROM changed x
    JOIN fanfics f ON f.id = x.fanfic_id
    JOIN categories c ON c.id = x.category_id
    WHERE f.status <> 'draft' AND NOT f.author_hidden
    GROUP BY x.category_id, f.language
    ON CONFLICT (category_id, language) DO UPDATE
    SET story_count = l.story_count + EXCLUDED.story_count,
        public_story_count = l.public_story_count + EXCLUDED.public_story_count,
        mature_story_count = l.mature_story_count + EXCLUDED.mature_story_count,
        mature_public_story_count = l.mature_public_story_count + EXCLUDED.mature_public_story_count,
        not_rated_story_count = l.not_rated_story_count + EXCLUDED.not_rated_story_count,
        not_rated_public_story_count = l.not_rated_public_story_count + EXCLUDED.not_rated_public_story_count;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_recount() RETURNS TRIGGER AS $$
BEGIN
    IF NOT EXISTS (SELECT category_id, fanfic_id FROM after_rows EXCEPT SELECT category_id, fanfic_id FROM before_rows)
       AND NOT EXISTS (SELECT category_id, fanfic_id FROM before_rows EXCEPT SELECT category_id, fanfic_id FROM after_rows) THEN
        RETURN NULL;
    END IF;

    PERFORM 1 FROM categories c
    WHERE c.id IN (
        SELECT moved.category_id
        FROM (
            SELECT category_id, fanfic_id FROM after_rows
            EXCEPT
            SELECT category_id, fanfic_id FROM before_rows
            UNION ALL
            (SELECT category_id, fanfic_id FROM before_rows
             EXCEPT
             SELECT category_id, fanfic_id FROM after_rows)
        ) moved
    )
    ORDER BY c.id FOR NO KEY UPDATE;

    UPDATE categories c
    SET story_count = c.story_count + counted.stories,
        public_story_count = c.public_story_count + counted.public_stories,
        mature_story_count = c.mature_story_count + counted.mature_stories,
        mature_public_story_count = c.mature_public_story_count + counted.mature_public_stories,
        not_rated_story_count = c.not_rated_story_count + counted.not_rated_stories,
        not_rated_public_story_count = c.not_rated_public_story_count + counted.not_rated_public_stories
    FROM (
        SELECT moved.category_id,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen')), 0)::int AS stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public'), 0)::int AS public_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit')), 0)::int AS mature_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public'), 0)::int AS mature_public_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating = 'not_rated'), 0)::int AS not_rated_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public'), 0)::int AS not_rated_public_stories
        FROM (
            SELECT category_id, fanfic_id, 1 AS direction FROM after_rows
            UNION ALL
            SELECT category_id, fanfic_id, -1 FROM before_rows
        ) moved
        JOIN fanfics f ON f.id = moved.fanfic_id
        WHERE f.status <> 'draft' AND NOT f.author_hidden
        GROUP BY moved.category_id
    ) counted
    WHERE c.id = counted.category_id
      AND (counted.stories <> 0 OR counted.public_stories <> 0 OR counted.mature_stories <> 0
           OR counted.mature_public_stories <> 0 OR counted.not_rated_stories <> 0 OR counted.not_rated_public_stories <> 0);

    INSERT INTO category_language_counts AS l (category_id, language, story_count, public_story_count, mature_story_count,
                                               mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
    SELECT moved.category_id, f.language,
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen')), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public'), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit')), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public'), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating = 'not_rated'), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public'), 0)
    FROM (
        SELECT category_id, fanfic_id, 1 AS direction FROM after_rows
        UNION ALL
        SELECT category_id, fanfic_id, -1 FROM before_rows
    ) moved
    JOIN fanfics f ON f.id = moved.fanfic_id
    JOIN categories c ON c.id = moved.category_id
    WHERE f.status <> 'draft' AND NOT f.author_hidden
    GROUP BY moved.category_id, f.language
    HAVING SUM(moved.direction) <> 0
    ON CONFLICT (category_id, language) DO UPDATE
    SET story_count = l.story_count + EXCLUDED.story_count,
        public_story_count = l.public_story_count + EXCLUDED.public_story_count,
        mature_story_count = l.mature_story_count + EXCLUDED.mature_story_count,
        mature_public_story_count = l.mature_public_story_count + EXCLUDED.mature_public_story_count,
        not_rated_story_count = l.not_rated_story_count + EXCLUDED.not_rated_story_count,
        not_rated_public_story_count = l.not_rated_public_story_count + EXCLUDED.not_rated_public_story_count;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfics_recount_categories() RETURNS TRIGGER AS $$
DECLARE
    was_live BOOLEAN := OLD.status <> 'draft' AND NOT OLD.author_hidden;
    was_public BOOLEAN := OLD.visibility = 'public';
    was_safe BOOLEAN := OLD.rating IN ('general', 'teen');
    was_mature BOOLEAN := OLD.rating IN ('mature', 'explicit');
    was_not_rated BOOLEAN := OLD.rating = 'not_rated';
    is_live BOOLEAN := false;
    is_public BOOLEAN := false;
    is_safe BOOLEAN := false;
    is_mature BOOLEAN := false;
    is_not_rated BOOLEAN := false;
    new_language TEXT := OLD.language;
    stories INTEGER;
    public_stories INTEGER;
    mature_stories INTEGER;
    mature_public_stories INTEGER;
    not_rated_stories INTEGER;
    not_rated_public_stories INTEGER;
BEGIN
    IF TG_OP <> 'DELETE' THEN
        is_live := NEW.status <> 'draft' AND NOT NEW.author_hidden;
        is_public := NEW.visibility = 'public';
        is_safe := NEW.rating IN ('general', 'teen');
        is_mature := NEW.rating IN ('mature', 'explicit');
        is_not_rated := NEW.rating = 'not_rated';
        new_language := NEW.language;
    END IF;

    stories := (is_live AND is_safe)::int - (was_live AND was_safe)::int;
    public_stories := (is_live AND is_safe AND is_public)::int - (was_live AND was_safe AND was_public)::int;
    mature_stories := (is_live AND is_mature)::int - (was_live AND was_mature)::int;
    mature_public_stories := (is_live AND is_mature AND is_public)::int - (was_live AND was_mature AND was_public)::int;
    not_rated_stories := (is_live AND is_not_rated)::int - (was_live AND was_not_rated)::int;
    not_rated_public_stories := (is_live AND is_not_rated AND is_public)::int - (was_live AND was_not_rated AND was_public)::int;

    IF stories <> 0 OR public_stories <> 0 OR mature_stories <> 0 OR mature_public_stories <> 0
        OR not_rated_stories <> 0 OR not_rated_public_stories <> 0
        OR (new_language <> OLD.language AND (was_live OR is_live)) THEN
        PERFORM 1 FROM categories c
        WHERE c.id IN (SELECT fc.category_id FROM fanfic_categories fc WHERE fc.fanfic_id = OLD.id)
        ORDER BY c.id FOR NO KEY UPDATE;

        UPDATE categories c
        SET story_count = c.story_count + stories,
            public_story_count = c.public_story_count + public_stories,
            mature_story_count = c.mature_story_count + mature_stories,
            mature_public_story_count = c.mature_public_story_count + mature_public_stories,
            not_rated_story_count = c.not_rated_story_count + not_rated_stories,
            not_rated_public_story_count = c.not_rated_public_story_count + not_rated_public_stories
        FROM fanfic_categories fc
        WHERE fc.fanfic_id = OLD.id AND c.id = fc.category_id
          AND (stories <> 0 OR public_stories <> 0 OR mature_stories <> 0 OR mature_public_stories <> 0
               OR not_rated_stories <> 0 OR not_rated_public_stories <> 0);

        INSERT INTO category_language_counts AS l (category_id, language, story_count, public_story_count, mature_story_count,
                                                   mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
        SELECT fc.category_id, moved.language, SUM(moved.stories), SUM(moved.public_stories), SUM(moved.mature_stories),
               SUM(moved.mature_public_stories), SUM(moved.not_rated_stories), SUM(moved.not_rated_public_stories)
        FROM fanfic_categories fc
        CROSS JOIN (
            SELECT OLD.language AS language,
                   -(was_live AND was_safe)::int AS stories, -(was_live AND was_safe AND was_public)::int AS public_stories,
                   -(was_live AND was_mature)::int AS mature_stories, -(was_live AND was_mature AND was_public)::int AS mature_public_stories,
                   -(was_live AND was_not_rated)::int AS not_rated_stories, -(was_live AND was_not_rated AND was_public)::int AS not_rated_public_stories
            WHERE was_live
            UNION ALL
            SELECT new_language,
                   (is_live AND is_safe)::int, (is_live AND is_safe AND is_public)::int,
                   (is_live AND is_mature)::int, (is_live AND is_mature AND is_public)::int,
                   (is_live AND is_not_rated)::int, (is_live AND is_not_rated AND is_public)::int
            WHERE is_live
        ) moved
        WHERE fc.fanfic_id = OLD.id
        GROUP BY fc.category_id, moved.language
        ON CONFLICT (category_id, language) DO UPDATE
        SET story_count = l.story_count + EXCLUDED.story_count,
            public_story_count = l.public_story_count + EXCLUDED.public_story_count,
            mature_story_count = l.mature_story_count + EXCLUDED.mature_story_count,
            mature_public_story_count = l.mature_public_story_count + EXCLUDED.mature_public_story_count,
            not_rated_story_count = l.not_rated_story_count + EXCLUDED.not_rated_story_count,
            not_rated_public_story_count = l.not_rated_public_story_count + EXCLUDED.not_rated_public_story_count;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfics_count_in_catalogue() RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO catalogue_story_counts AS c (scope, language, story_count, public_story_count, mature_story_count,
                                            mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
    SELECT moved.scope, moved.language, SUM(t.story_count), SUM(t.public_story_count), SUM(t.mature_story_count),
           SUM(t.mature_public_story_count), SUM(t.not_rated_story_count), SUM(t.not_rated_public_story_count)
    FROM (
        SELECT scope, OLD.language AS language, OLD.status AS status, OLD.author_hidden AS author_hidden,
               OLD.rating AS rating, OLD.visibility AS visibility, -1 AS direction
        FROM unnest(OLD.catalogue_scopes) AS scope
        WHERE TG_OP <> 'INSERT'
        UNION ALL
        SELECT scope, NEW.language, NEW.status, NEW.author_hidden, NEW.rating, NEW.visibility, 1
        FROM unnest(NEW.catalogue_scopes) AS scope
        WHERE TG_OP <> 'DELETE'
    ) moved
    CROSS JOIN LATERAL story_tally(moved.status, moved.author_hidden, moved.rating, moved.visibility, moved.direction) t
    GROUP BY moved.scope, moved.language
    ORDER BY moved.scope, moved.language
    ON CONFLICT (scope, language) DO UPDATE
    SET story_count = c.story_count + EXCLUDED.story_count,
        public_story_count = c.public_story_count + EXCLUDED.public_story_count,
        mature_story_count = c.mature_story_count + EXCLUDED.mature_story_count,
        mature_public_story_count = c.mature_public_story_count + EXCLUDED.mature_public_story_count,
        not_rated_story_count = c.not_rated_story_count + EXCLUDED.not_rated_story_count,
        not_rated_public_story_count = c.not_rated_public_story_count + EXCLUDED.not_rated_public_story_count;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION tags_count_links() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    PERFORM 1 FROM tags tg WHERE tg.id IN (SELECT changed.tag_id FROM changed) ORDER BY tg.name FOR NO KEY UPDATE;

    INSERT INTO tag_language_counts AS l (tag_id, language, story_count, public_story_count, mature_story_count,
                                         mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
    SELECT x.tag_id, f.language, SUM(t.story_count), SUM(t.public_story_count), SUM(t.mature_story_count),
           SUM(t.mature_public_story_count), SUM(t.not_rated_story_count), SUM(t.not_rated_public_story_count)
    FROM changed x
    JOIN fanfics f ON f.id = x.fanfic_id
    JOIN tags tg ON tg.id = x.tag_id
    CROSS JOIN LATERAL story_tally(f.status, f.author_hidden, f.rating, f.visibility, direction) t
    GROUP BY x.tag_id, f.language
    ORDER BY x.tag_id, f.language
    ON CONFLICT (tag_id, language) DO UPDATE
    SET story_count = l.story_count + EXCLUDED.story_count,
        public_story_count = l.public_story_count + EXCLUDED.public_story_count,
        mature_story_count = l.mature_story_count + EXCLUDED.mature_story_count,
        mature_public_story_count = l.mature_public_story_count + EXCLUDED.mature_public_story_count,
        not_rated_story_count = l.not_rated_story_count + EXCLUDED.not_rated_story_count,
        not_rated_public_story_count = l.not_rated_public_story_count + EXCLUDED.not_rated_public_story_count;

    IF direction < 0 THEN
        DELETE FROM tags tg
        WHERE tg.id IN (SELECT changed.tag_id FROM changed)
          AND NOT EXISTS (SELECT 1 FROM fanfic_tags ft WHERE ft.tag_id = tg.id);
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION tags_recount_links() RETURNS TRIGGER AS $$
BEGIN
    PERFORM 1 FROM tags tg
    WHERE tg.id IN (SELECT before_rows.tag_id FROM before_rows UNION SELECT after_rows.tag_id FROM after_rows)
    ORDER BY tg.name FOR NO KEY UPDATE;

    INSERT INTO tag_language_counts AS l (tag_id, language, story_count, public_story_count, mature_story_count,
                                         mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
    SELECT moved.tag_id, f.language, SUM(t.story_count), SUM(t.public_story_count), SUM(t.mature_story_count),
           SUM(t.mature_public_story_count), SUM(t.not_rated_story_count), SUM(t.not_rated_public_story_count)
    FROM (
        SELECT tag_id, fanfic_id, 1 AS direction FROM after_rows
        UNION ALL
        SELECT tag_id, fanfic_id, -1 FROM before_rows
    ) moved
    JOIN fanfics f ON f.id = moved.fanfic_id
    JOIN tags tg ON tg.id = moved.tag_id
    CROSS JOIN LATERAL story_tally(f.status, f.author_hidden, f.rating, f.visibility, moved.direction) t
    GROUP BY moved.tag_id, f.language
    HAVING SUM(moved.direction) <> 0
    ORDER BY moved.tag_id, f.language
    ON CONFLICT (tag_id, language) DO UPDATE
    SET story_count = l.story_count + EXCLUDED.story_count,
        public_story_count = l.public_story_count + EXCLUDED.public_story_count,
        mature_story_count = l.mature_story_count + EXCLUDED.mature_story_count,
        mature_public_story_count = l.mature_public_story_count + EXCLUDED.mature_public_story_count,
        not_rated_story_count = l.not_rated_story_count + EXCLUDED.not_rated_story_count,
        not_rated_public_story_count = l.not_rated_public_story_count + EXCLUDED.not_rated_public_story_count;

    DELETE FROM tags tg
    WHERE tg.id IN (SELECT before_rows.tag_id FROM before_rows)
      AND NOT EXISTS (SELECT 1 FROM fanfic_tags ft WHERE ft.tag_id = tg.id);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfics_count_tags() RETURNS TRIGGER AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        DELETE FROM fanfic_tags WHERE fanfic_id = OLD.id;
        RETURN OLD;
    END IF;

    PERFORM 1 FROM tags tg
    WHERE tg.id IN (SELECT ft.tag_id FROM fanfic_tags ft WHERE ft.fanfic_id = NEW.id)
    ORDER BY tg.name FOR NO KEY UPDATE;

    INSERT INTO tag_language_counts AS l (tag_id, language, story_count, public_story_count, mature_story_count,
                                         mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
    SELECT ft.tag_id, moved.language, SUM(t.story_count), SUM(t.public_story_count), SUM(t.mature_story_count),
           SUM(t.mature_public_story_count), SUM(t.not_rated_story_count), SUM(t.not_rated_public_story_count)
    FROM fanfic_tags ft
    CROSS JOIN (
        VALUES (OLD.language, OLD.status, OLD.author_hidden, OLD.rating, OLD.visibility, -1),
               (NEW.language, NEW.status, NEW.author_hidden, NEW.rating, NEW.visibility, 1)
    ) AS moved (language, status, author_hidden, rating, visibility, direction)
    CROSS JOIN LATERAL story_tally(moved.status, moved.author_hidden, moved.rating, moved.visibility, moved.direction) t
    WHERE ft.fanfic_id = NEW.id
    GROUP BY ft.tag_id, moved.language
    ORDER BY ft.tag_id, moved.language
    ON CONFLICT (tag_id, language) DO UPDATE
    SET story_count = l.story_count + EXCLUDED.story_count,
        public_story_count = l.public_story_count + EXCLUDED.public_story_count,
        mature_story_count = l.mature_story_count + EXCLUDED.mature_story_count,
        mature_public_story_count = l.mature_public_story_count + EXCLUDED.mature_public_story_count,
        not_rated_story_count = l.not_rated_story_count + EXCLUDED.not_rated_story_count,
        not_rated_public_story_count = l.not_rated_public_story_count + EXCLUDED.not_rated_public_story_count;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfics_count_pairings() RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO character_pairing_language_counts AS c (character_id, partner_id, kind, language, story_count, public_story_count,
                                                       mature_story_count, mature_public_story_count, not_rated_story_count,
                                                       not_rated_public_story_count)
    SELECT split_part(moved.pairing, ':', 1)::uuid, split_part(moved.pairing, ':', 2)::uuid, split_part(moved.pairing, ':', 3),
           moved.language, SUM(t.story_count), SUM(t.public_story_count), SUM(t.mature_story_count),
           SUM(t.mature_public_story_count), SUM(t.not_rated_story_count), SUM(t.not_rated_public_story_count)
    FROM (
        SELECT pairing, OLD.language AS language, OLD.status AS status, OLD.author_hidden AS author_hidden,
               OLD.rating AS rating, OLD.visibility AS visibility, -1 AS direction
        FROM unnest(OLD.pairing_keys) AS pairing
        WHERE TG_OP <> 'INSERT'
        UNION ALL
        SELECT pairing, NEW.language, NEW.status, NEW.author_hidden, NEW.rating, NEW.visibility, 1
        FROM unnest(NEW.pairing_keys) AS pairing
        WHERE TG_OP <> 'DELETE'
    ) moved
    CROSS JOIN LATERAL story_tally(moved.status, moved.author_hidden, moved.rating, moved.visibility, moved.direction) t
    GROUP BY moved.pairing, moved.language
    ORDER BY 1, 2, 3, 4
    ON CONFLICT (character_id, partner_id, kind, language) DO UPDATE
    SET story_count = c.story_count + EXCLUDED.story_count,
        public_story_count = c.public_story_count + EXCLUDED.public_story_count,
        mature_story_count = c.mature_story_count + EXCLUDED.mature_story_count,
        mature_public_story_count = c.mature_public_story_count + EXCLUDED.mature_public_story_count,
        not_rated_story_count = c.not_rated_story_count + EXCLUDED.not_rated_story_count,
        not_rated_public_story_count = c.not_rated_public_story_count + EXCLUDED.not_rated_public_story_count;

    IF TG_OP <> 'INSERT' THEN
        DELETE FROM character_pairing_language_counts c
        WHERE c.story_count + c.mature_story_count + c.not_rated_story_count = 0
          AND c.language = OLD.language
          AND (c.character_id, c.partner_id, c.kind) IN (
              SELECT split_part(gone, ':', 1)::uuid, split_part(gone, ':', 2)::uuid, split_part(gone, ':', 3)
              FROM unnest(OLD.pairing_keys) AS gone
          );
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER fanfics_recount_categories_update ON fanfics;
CREATE TRIGGER fanfics_recount_categories_update
    AFTER UPDATE OF status, visibility, rating, language, author_hidden ON fanfics
    FOR EACH ROW EXECUTE FUNCTION fanfics_recount_categories();

DROP TRIGGER fanfics_totals_changed ON fanfics;
CREATE TRIGGER fanfics_totals_changed
    AFTER UPDATE OF status, rating, visibility, catalogue_scopes, language, author_hidden ON fanfics
    FOR EACH ROW
    WHEN (OLD.status IS DISTINCT FROM NEW.status OR OLD.rating IS DISTINCT FROM NEW.rating
          OR OLD.visibility IS DISTINCT FROM NEW.visibility OR OLD.catalogue_scopes IS DISTINCT FROM NEW.catalogue_scopes
          OR OLD.language IS DISTINCT FROM NEW.language OR OLD.author_hidden IS DISTINCT FROM NEW.author_hidden)
    EXECUTE FUNCTION fanfics_count_in_catalogue();

DROP TRIGGER fanfics_count_tags_update ON fanfics;
CREATE TRIGGER fanfics_count_tags_update
    AFTER UPDATE OF status, rating, visibility, language, author_hidden ON fanfics
    FOR EACH ROW
    WHEN (OLD.status IS DISTINCT FROM NEW.status OR OLD.rating IS DISTINCT FROM NEW.rating
          OR OLD.visibility IS DISTINCT FROM NEW.visibility OR OLD.language IS DISTINCT FROM NEW.language
          OR OLD.author_hidden IS DISTINCT FROM NEW.author_hidden)
    EXECUTE FUNCTION fanfics_count_tags();

DROP TRIGGER fanfics_write_pairing_counts_changed ON fanfics;
CREATE TRIGGER fanfics_write_pairing_counts_changed
    AFTER UPDATE OF status, rating, visibility, pairing_keys, language, author_hidden ON fanfics
    FOR EACH ROW
    WHEN (OLD.status IS DISTINCT FROM NEW.status OR OLD.rating IS DISTINCT FROM NEW.rating
          OR OLD.visibility IS DISTINCT FROM NEW.visibility OR OLD.pairing_keys IS DISTINCT FROM NEW.pairing_keys
          OR OLD.language IS DISTINCT FROM NEW.language OR OLD.author_hidden IS DISTINCT FROM NEW.author_hidden)
    EXECUTE FUNCTION fanfics_count_pairings();

DROP TABLE character_pairing_counts;
ALTER TABLE tags DROP COLUMN story_count, DROP COLUMN unhidden_story_count;
ALTER TABLE category_totals DROP COLUMN story_count, DROP COLUMN public_story_count;

UPDATE fanfics f
SET author_hidden = TRUE
FROM users u
WHERE u.id = f.user_id AND u.banned_at IS NOT NULL;

-- +goose Down
UPDATE fanfics SET author_hidden = FALSE WHERE author_hidden;

ALTER TABLE category_totals
    ADD COLUMN story_count BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN public_story_count BIGINT NOT NULL DEFAULT 0;

UPDATE category_totals t
SET story_count = counted.stories, public_story_count = counted.public_stories
FROM (
    SELECT s.scope, SUM(s.story_count) AS stories, SUM(s.public_story_count) AS public_stories
    FROM catalogue_story_counts s
    GROUP BY s.scope
) counted
WHERE t.scope = counted.scope;

ALTER TABLE tags
    ADD COLUMN story_count INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN unhidden_story_count INTEGER NOT NULL DEFAULT 0;

UPDATE tags tg
SET story_count = counted.stories, unhidden_story_count = counted.unhidden
FROM (
    SELECT l.tag_id, SUM(l.story_count + l.mature_story_count + l.not_rated_story_count)::int AS stories,
           SUM(l.story_count + l.not_rated_story_count)::int AS unhidden
    FROM tag_language_counts l
    GROUP BY l.tag_id
) counted
WHERE tg.id = counted.tag_id;

CREATE TABLE character_pairing_counts (
    character_id UUID NOT NULL,
    partner_id UUID NOT NULL,
    kind TEXT NOT NULL,
    story_count INTEGER NOT NULL,
    PRIMARY KEY (character_id, partner_id, kind)
);

CREATE INDEX idx_character_pairing_counts_popular ON character_pairing_counts (character_id, story_count DESC, partner_id, kind);

INSERT INTO character_pairing_counts (character_id, partner_id, kind, story_count)
SELECT split_part(pairing, ':', 1)::uuid, split_part(pairing, ':', 2)::uuid, split_part(pairing, ':', 3), COUNT(*)
FROM fanfics f
CROSS JOIN LATERAL unnest(f.pairing_keys) AS pairing
WHERE f.status <> 'draft'
GROUP BY pairing;

DROP TRIGGER fanfics_write_pairing_counts_changed ON fanfics;
CREATE TRIGGER fanfics_write_pairing_counts_changed
    AFTER UPDATE OF status, pairing_keys ON fanfics
    FOR EACH ROW
    WHEN (OLD.status IS DISTINCT FROM NEW.status OR OLD.pairing_keys IS DISTINCT FROM NEW.pairing_keys)
    EXECUTE FUNCTION fanfics_count_pairings();

DROP TRIGGER fanfics_count_tags_update ON fanfics;
CREATE TRIGGER fanfics_count_tags_update
    AFTER UPDATE OF status, rating ON fanfics
    FOR EACH ROW
    WHEN (OLD.status IS DISTINCT FROM NEW.status OR OLD.rating IS DISTINCT FROM NEW.rating)
    EXECUTE FUNCTION fanfics_count_tags();

DROP TRIGGER fanfics_totals_changed ON fanfics;
CREATE TRIGGER fanfics_totals_changed
    AFTER UPDATE OF status, rating, visibility, catalogue_scopes ON fanfics
    FOR EACH ROW
    WHEN (OLD.status IS DISTINCT FROM NEW.status OR OLD.rating IS DISTINCT FROM NEW.rating
          OR OLD.visibility IS DISTINCT FROM NEW.visibility OR OLD.catalogue_scopes IS DISTINCT FROM NEW.catalogue_scopes)
    EXECUTE FUNCTION fanfics_count_in_catalogue();

DROP TRIGGER fanfics_recount_categories_update ON fanfics;
CREATE TRIGGER fanfics_recount_categories_update
    AFTER UPDATE OF status, visibility, rating, language ON fanfics
    FOR EACH ROW EXECUTE FUNCTION fanfics_recount_categories();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfics_count_pairings() RETURNS TRIGGER AS $$
DECLARE
    old_keys TEXT[] := '{}';
    new_keys TEXT[] := '{}';
BEGIN
    IF TG_OP <> 'INSERT' AND OLD.status <> 'draft' THEN
        old_keys := OLD.pairing_keys;
    END IF;

    IF TG_OP <> 'DELETE' AND NEW.status <> 'draft' THEN
        new_keys := NEW.pairing_keys;
    END IF;

    IF old_keys = new_keys THEN
        RETURN NULL;
    END IF;

    INSERT INTO character_pairing_counts AS t (character_id, partner_id, kind, story_count)
    SELECT split_part(moved.pairing, ':', 1)::uuid, split_part(moved.pairing, ':', 2)::uuid, split_part(moved.pairing, ':', 3),
           SUM(moved.direction)
    FROM (
        SELECT unnest(old_keys) AS pairing, -1 AS direction
        UNION ALL
        SELECT unnest(new_keys), 1
    ) moved
    GROUP BY moved.pairing
    HAVING SUM(moved.direction) <> 0
    ORDER BY 1, 2, 3
    ON CONFLICT (character_id, partner_id, kind) DO UPDATE
    SET story_count = t.story_count + EXCLUDED.story_count;

    DELETE FROM character_pairing_counts c
    WHERE c.story_count <= 0
      AND (c.character_id, c.partner_id, c.kind) IN (
          SELECT split_part(gone, ':', 1)::uuid, split_part(gone, ':', 2)::uuid, split_part(gone, ':', 3)
          FROM unnest(old_keys) AS gone
      );

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfics_count_tags() RETURNS TRIGGER AS $$
DECLARE
    was_live BOOLEAN := OLD.status <> 'draft';
    was_unhidden BOOLEAN := OLD.status <> 'draft' AND OLD.rating NOT IN ('mature', 'explicit');
    is_live BOOLEAN;
    is_unhidden BOOLEAN;
    stories INTEGER;
    unhidden INTEGER;
BEGIN
    IF TG_OP = 'DELETE' THEN
        DELETE FROM fanfic_tags WHERE fanfic_id = OLD.id;
        RETURN OLD;
    END IF;

    is_live := NEW.status <> 'draft';
    is_unhidden := is_live AND NEW.rating NOT IN ('mature', 'explicit');
    stories := is_live::int - was_live::int;
    unhidden := is_unhidden::int - was_unhidden::int;

    IF stories <> 0 OR unhidden <> 0 THEN
        PERFORM 1 FROM tags t
        WHERE t.id IN (SELECT ft.tag_id FROM fanfic_tags ft WHERE ft.fanfic_id = NEW.id)
        ORDER BY t.name FOR NO KEY UPDATE;

        UPDATE tags t
        SET story_count = t.story_count + stories,
            unhidden_story_count = t.unhidden_story_count + unhidden
        FROM fanfic_tags ft
        WHERE ft.fanfic_id = NEW.id AND t.id = ft.tag_id;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION tags_recount_links() RETURNS TRIGGER AS $$
BEGIN
    PERFORM 1 FROM tags t
    WHERE t.id IN (SELECT before_rows.tag_id FROM before_rows UNION SELECT after_rows.tag_id FROM after_rows)
    ORDER BY t.name FOR NO KEY UPDATE;

    UPDATE tags t
    SET story_count = t.story_count + counted.stories,
        unhidden_story_count = t.unhidden_story_count + counted.unhidden
    FROM (
        SELECT moved.tag_id,
               SUM(moved.direction)::int AS stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating NOT IN ('mature', 'explicit')), 0)::int AS unhidden
        FROM (
            SELECT tag_id, fanfic_id, 1 AS direction FROM after_rows
            UNION ALL
            SELECT tag_id, fanfic_id, -1 FROM before_rows
        ) moved
        JOIN fanfics f ON f.id = moved.fanfic_id
        WHERE f.status <> 'draft'
        GROUP BY moved.tag_id
        HAVING SUM(moved.direction) <> 0
    ) counted
    WHERE t.id = counted.tag_id;

    DELETE FROM tags t
    WHERE t.id IN (SELECT before_rows.tag_id FROM before_rows)
      AND NOT EXISTS (SELECT 1 FROM fanfic_tags ft WHERE ft.tag_id = t.id);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION tags_count_links() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    PERFORM 1 FROM tags t WHERE t.id IN (SELECT changed.tag_id FROM changed) ORDER BY t.name FOR NO KEY UPDATE;

    UPDATE tags t
    SET story_count = t.story_count + direction * counted.stories,
        unhidden_story_count = t.unhidden_story_count + direction * counted.unhidden
    FROM (
        SELECT x.tag_id,
               COUNT(*)::int AS stories,
               COUNT(*) FILTER (WHERE f.rating NOT IN ('mature', 'explicit'))::int AS unhidden
        FROM changed x
        JOIN fanfics f ON f.id = x.fanfic_id
        WHERE f.status <> 'draft'
        GROUP BY x.tag_id
    ) counted
    WHERE t.id = counted.tag_id;

    IF direction < 0 THEN
        DELETE FROM tags t
        WHERE t.id IN (SELECT changed.tag_id FROM changed)
          AND NOT EXISTS (SELECT 1 FROM fanfic_tags ft WHERE ft.tag_id = t.id);
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfics_count_in_catalogue() RETURNS TRIGGER AS $$
DECLARE
    old_scopes TEXT[] := '{}';
    new_scopes TEXT[] := '{}';
    was_counted BOOLEAN := false;
    was_public BOOLEAN := false;
    is_counted BOOLEAN := false;
    is_public BOOLEAN := false;
BEGIN
    IF TG_OP <> 'INSERT' THEN
        old_scopes := OLD.catalogue_scopes;
        was_counted := OLD.status <> 'draft' AND OLD.rating IN ('general', 'teen');
        was_public := was_counted AND OLD.visibility = 'public';
    END IF;

    IF TG_OP <> 'DELETE' THEN
        new_scopes := NEW.catalogue_scopes;
        is_counted := NEW.status <> 'draft' AND NEW.rating IN ('general', 'teen');
        is_public := is_counted AND NEW.visibility = 'public';
    END IF;

    INSERT INTO category_totals AS t (scope, story_count, public_story_count)
    SELECT moved.scope, SUM(moved.stories), SUM(moved.public_stories)
    FROM (
        SELECT scope, -1 AS stories, -was_public::int AS public_stories FROM unnest(old_scopes) AS scope WHERE was_counted
        UNION ALL
        SELECT scope, 1, is_public::int FROM unnest(new_scopes) AS scope WHERE is_counted
    ) moved
    GROUP BY moved.scope
    HAVING SUM(moved.stories) <> 0 OR SUM(moved.public_stories) <> 0
    ORDER BY moved.scope
    ON CONFLICT (scope) DO UPDATE
    SET story_count = t.story_count + EXCLUDED.story_count,
        public_story_count = t.public_story_count + EXCLUDED.public_story_count;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfics_recount_categories() RETURNS TRIGGER AS $$
DECLARE
    was_live BOOLEAN := OLD.status <> 'draft';
    was_public BOOLEAN := OLD.visibility = 'public';
    was_safe BOOLEAN := OLD.rating IN ('general', 'teen');
    was_mature BOOLEAN := OLD.rating IN ('mature', 'explicit');
    was_not_rated BOOLEAN := OLD.rating = 'not_rated';
    is_live BOOLEAN := false;
    is_public BOOLEAN := false;
    is_safe BOOLEAN := false;
    is_mature BOOLEAN := false;
    is_not_rated BOOLEAN := false;
    new_language TEXT := OLD.language;
    stories INTEGER;
    public_stories INTEGER;
    mature_stories INTEGER;
    mature_public_stories INTEGER;
    not_rated_stories INTEGER;
    not_rated_public_stories INTEGER;
BEGIN
    IF TG_OP <> 'DELETE' THEN
        is_live := NEW.status <> 'draft';
        is_public := NEW.visibility = 'public';
        is_safe := NEW.rating IN ('general', 'teen');
        is_mature := NEW.rating IN ('mature', 'explicit');
        is_not_rated := NEW.rating = 'not_rated';
        new_language := NEW.language;
    END IF;

    stories := (is_live AND is_safe)::int - (was_live AND was_safe)::int;
    public_stories := (is_live AND is_safe AND is_public)::int - (was_live AND was_safe AND was_public)::int;
    mature_stories := (is_live AND is_mature)::int - (was_live AND was_mature)::int;
    mature_public_stories := (is_live AND is_mature AND is_public)::int - (was_live AND was_mature AND was_public)::int;
    not_rated_stories := (is_live AND is_not_rated)::int - (was_live AND was_not_rated)::int;
    not_rated_public_stories := (is_live AND is_not_rated AND is_public)::int - (was_live AND was_not_rated AND was_public)::int;

    IF stories <> 0 OR public_stories <> 0 OR mature_stories <> 0 OR mature_public_stories <> 0
        OR not_rated_stories <> 0 OR not_rated_public_stories <> 0
        OR (new_language <> OLD.language AND (was_live OR is_live)) THEN
        PERFORM 1 FROM categories c
        WHERE c.id IN (SELECT fc.category_id FROM fanfic_categories fc WHERE fc.fanfic_id = OLD.id)
        ORDER BY c.id FOR NO KEY UPDATE;

        UPDATE categories c
        SET story_count = c.story_count + stories,
            public_story_count = c.public_story_count + public_stories,
            mature_story_count = c.mature_story_count + mature_stories,
            mature_public_story_count = c.mature_public_story_count + mature_public_stories,
            not_rated_story_count = c.not_rated_story_count + not_rated_stories,
            not_rated_public_story_count = c.not_rated_public_story_count + not_rated_public_stories
        FROM fanfic_categories fc
        WHERE fc.fanfic_id = OLD.id AND c.id = fc.category_id
          AND (stories <> 0 OR public_stories <> 0 OR mature_stories <> 0 OR mature_public_stories <> 0
               OR not_rated_stories <> 0 OR not_rated_public_stories <> 0);

        INSERT INTO category_language_counts AS l (category_id, language, story_count, public_story_count, mature_story_count,
                                                   mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
        SELECT fc.category_id, moved.language, SUM(moved.stories), SUM(moved.public_stories), SUM(moved.mature_stories),
               SUM(moved.mature_public_stories), SUM(moved.not_rated_stories), SUM(moved.not_rated_public_stories)
        FROM fanfic_categories fc
        CROSS JOIN (
            SELECT OLD.language AS language,
                   -(was_live AND was_safe)::int AS stories, -(was_live AND was_safe AND was_public)::int AS public_stories,
                   -(was_live AND was_mature)::int AS mature_stories, -(was_live AND was_mature AND was_public)::int AS mature_public_stories,
                   -(was_live AND was_not_rated)::int AS not_rated_stories, -(was_live AND was_not_rated AND was_public)::int AS not_rated_public_stories
            WHERE was_live
            UNION ALL
            SELECT new_language,
                   (is_live AND is_safe)::int, (is_live AND is_safe AND is_public)::int,
                   (is_live AND is_mature)::int, (is_live AND is_mature AND is_public)::int,
                   (is_live AND is_not_rated)::int, (is_live AND is_not_rated AND is_public)::int
            WHERE is_live
        ) moved
        WHERE fc.fanfic_id = OLD.id
        GROUP BY fc.category_id, moved.language
        ON CONFLICT (category_id, language) DO UPDATE
        SET story_count = l.story_count + EXCLUDED.story_count,
            public_story_count = l.public_story_count + EXCLUDED.public_story_count,
            mature_story_count = l.mature_story_count + EXCLUDED.mature_story_count,
            mature_public_story_count = l.mature_public_story_count + EXCLUDED.mature_public_story_count,
            not_rated_story_count = l.not_rated_story_count + EXCLUDED.not_rated_story_count,
            not_rated_public_story_count = l.not_rated_public_story_count + EXCLUDED.not_rated_public_story_count;
    END IF;

    IF TG_OP = 'DELETE' THEN
        RETURN OLD;
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_recount() RETURNS TRIGGER AS $$
BEGIN
    IF NOT EXISTS (SELECT category_id, fanfic_id FROM after_rows EXCEPT SELECT category_id, fanfic_id FROM before_rows)
       AND NOT EXISTS (SELECT category_id, fanfic_id FROM before_rows EXCEPT SELECT category_id, fanfic_id FROM after_rows) THEN
        RETURN NULL;
    END IF;

    PERFORM 1 FROM categories c
    WHERE c.id IN (
        SELECT moved.category_id
        FROM (
            SELECT category_id, fanfic_id FROM after_rows
            EXCEPT
            SELECT category_id, fanfic_id FROM before_rows
            UNION ALL
            (SELECT category_id, fanfic_id FROM before_rows
             EXCEPT
             SELECT category_id, fanfic_id FROM after_rows)
        ) moved
    )
    ORDER BY c.id FOR NO KEY UPDATE;

    UPDATE categories c
    SET story_count = c.story_count + counted.stories,
        public_story_count = c.public_story_count + counted.public_stories,
        mature_story_count = c.mature_story_count + counted.mature_stories,
        mature_public_story_count = c.mature_public_story_count + counted.mature_public_stories,
        not_rated_story_count = c.not_rated_story_count + counted.not_rated_stories,
        not_rated_public_story_count = c.not_rated_public_story_count + counted.not_rated_public_stories
    FROM (
        SELECT moved.category_id,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen')), 0)::int AS stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public'), 0)::int AS public_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit')), 0)::int AS mature_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public'), 0)::int AS mature_public_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating = 'not_rated'), 0)::int AS not_rated_stories,
               COALESCE(SUM(moved.direction) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public'), 0)::int AS not_rated_public_stories
        FROM (
            SELECT category_id, fanfic_id, 1 AS direction FROM after_rows
            UNION ALL
            SELECT category_id, fanfic_id, -1 FROM before_rows
        ) moved
        JOIN fanfics f ON f.id = moved.fanfic_id
        WHERE f.status <> 'draft'
        GROUP BY moved.category_id
    ) counted
    WHERE c.id = counted.category_id
      AND (counted.stories <> 0 OR counted.public_stories <> 0 OR counted.mature_stories <> 0
           OR counted.mature_public_stories <> 0 OR counted.not_rated_stories <> 0 OR counted.not_rated_public_stories <> 0);

    INSERT INTO category_language_counts AS l (category_id, language, story_count, public_story_count, mature_story_count,
                                               mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
    SELECT moved.category_id, f.language,
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen')), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public'), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit')), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public'), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating = 'not_rated'), 0),
           COALESCE(SUM(moved.direction) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public'), 0)
    FROM (
        SELECT category_id, fanfic_id, 1 AS direction FROM after_rows
        UNION ALL
        SELECT category_id, fanfic_id, -1 FROM before_rows
    ) moved
    JOIN fanfics f ON f.id = moved.fanfic_id
    JOIN categories c ON c.id = moved.category_id
    WHERE f.status <> 'draft'
    GROUP BY moved.category_id, f.language
    HAVING SUM(moved.direction) <> 0
    ON CONFLICT (category_id, language) DO UPDATE
    SET story_count = l.story_count + EXCLUDED.story_count,
        public_story_count = l.public_story_count + EXCLUDED.public_story_count,
        mature_story_count = l.mature_story_count + EXCLUDED.mature_story_count,
        mature_public_story_count = l.mature_public_story_count + EXCLUDED.mature_public_story_count,
        not_rated_story_count = l.not_rated_story_count + EXCLUDED.not_rated_story_count,
        not_rated_public_story_count = l.not_rated_public_story_count + EXCLUDED.not_rated_public_story_count;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fanfic_categories_count() RETURNS TRIGGER AS $$
DECLARE
    direction INTEGER := TG_ARGV[0]::int;
BEGIN
    PERFORM 1 FROM categories c WHERE c.id IN (SELECT changed.category_id FROM changed) ORDER BY c.id FOR NO KEY UPDATE;

    UPDATE categories c
    SET story_count = c.story_count + direction * counted.stories,
        public_story_count = c.public_story_count + direction * counted.public_stories,
        mature_story_count = c.mature_story_count + direction * counted.mature_stories,
        mature_public_story_count = c.mature_public_story_count + direction * counted.mature_public_stories,
        not_rated_story_count = c.not_rated_story_count + direction * counted.not_rated_stories,
        not_rated_public_story_count = c.not_rated_public_story_count + direction * counted.not_rated_public_stories
    FROM (
        SELECT x.category_id,
               COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen'))::int AS stories,
               COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public')::int AS public_stories,
               COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit'))::int AS mature_stories,
               COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public')::int AS mature_public_stories,
               COUNT(*) FILTER (WHERE f.rating = 'not_rated')::int AS not_rated_stories,
               COUNT(*) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public')::int AS not_rated_public_stories
        FROM changed x
        JOIN fanfics f ON f.id = x.fanfic_id
        WHERE f.status <> 'draft'
        GROUP BY x.category_id
    ) counted
    WHERE c.id = counted.category_id;

    INSERT INTO category_language_counts AS l (category_id, language, story_count, public_story_count, mature_story_count,
                                               mature_public_story_count, not_rated_story_count, not_rated_public_story_count)
    SELECT x.category_id, f.language,
           direction * COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen')),
           direction * COUNT(*) FILTER (WHERE f.rating IN ('general', 'teen') AND f.visibility = 'public'),
           direction * COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit')),
           direction * COUNT(*) FILTER (WHERE f.rating IN ('mature', 'explicit') AND f.visibility = 'public'),
           direction * COUNT(*) FILTER (WHERE f.rating = 'not_rated'),
           direction * COUNT(*) FILTER (WHERE f.rating = 'not_rated' AND f.visibility = 'public')
    FROM changed x
    JOIN fanfics f ON f.id = x.fanfic_id
    JOIN categories c ON c.id = x.category_id
    WHERE f.status <> 'draft'
    GROUP BY x.category_id, f.language
    ON CONFLICT (category_id, language) DO UPDATE
    SET story_count = l.story_count + EXCLUDED.story_count,
        public_story_count = l.public_story_count + EXCLUDED.public_story_count,
        mature_story_count = l.mature_story_count + EXCLUDED.mature_story_count,
        mature_public_story_count = l.mature_public_story_count + EXCLUDED.mature_public_story_count,
        not_rated_story_count = l.not_rated_story_count + EXCLUDED.not_rated_story_count,
        not_rated_public_story_count = l.not_rated_public_story_count + EXCLUDED.not_rated_public_story_count;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP FUNCTION category_stories(UUID, UUID, BOOLEAN, TEXT[], UUID[]);

-- +goose StatementBegin
CREATE FUNCTION category_stories(category_id UUID, reader UUID, hides_mature BOOLEAN, languages TEXT[])
RETURNS TABLE (shown BIGINT, hidden BIGINT) AS $$
    SELECT counted.shown, counted.everything - counted.shown
    FROM (
        SELECT CASE WHEN reader = '00000000-0000-0000-0000-000000000000'::uuid THEN n.public_story_count
                    WHEN hides_mature THEN n.story_count + n.not_rated_story_count
                    ELSE n.story_count + n.mature_story_count + n.not_rated_story_count
               END AS shown,
               CASE WHEN reader = '00000000-0000-0000-0000-000000000000'::uuid
                        THEN c.public_story_count + c.mature_public_story_count + c.not_rated_public_story_count
                    ELSE c.story_count + c.mature_story_count + c.not_rated_story_count
               END AS everything
        FROM public.categories c
        CROSS JOIN LATERAL (
            SELECT c.story_count::bigint AS story_count, c.public_story_count::bigint AS public_story_count,
                   c.mature_story_count::bigint AS mature_story_count, c.not_rated_story_count::bigint AS not_rated_story_count
            WHERE cardinality(languages) = 0
            UNION ALL
            SELECT COALESCE(SUM(l.story_count), 0), COALESCE(SUM(l.public_story_count), 0),
                   COALESCE(SUM(l.mature_story_count), 0), COALESCE(SUM(l.not_rated_story_count), 0)
            FROM public.category_language_counts l
            WHERE l.category_id = c.id AND l.language = ANY(languages)
            HAVING cardinality(languages) > 0
        ) n
        WHERE c.id = category_id
    ) counted
$$ LANGUAGE sql STABLE PARALLEL SAFE;
-- +goose StatementEnd

DROP TRIGGER users_hide_stories ON users;
DROP FUNCTION users_hide_stories();
DROP TRIGGER fanfics_take_author_standing ON fanfics;
DROP FUNCTION fanfics_take_author_standing();

DROP FUNCTION character_pairing_stories(UUID, UUID, BOOLEAN, TEXT[], UUID[]);
DROP FUNCTION tag_stories(UUID, UUID, BOOLEAN, TEXT[], UUID[]);
DROP TABLE character_pairing_language_counts;
DROP TABLE tag_language_counts;
DROP FUNCTION catalogue_stories(TEXT, UUID, BOOLEAN, TEXT[], UUID[]);
DROP TABLE catalogue_story_counts;

DROP FUNCTION stories_shown(TEXT, UUID, BOOLEAN, TEXT[], BIGINT, BIGINT, BIGINT, BIGINT, BIGINT, BIGINT);
DROP FUNCTION stories_reachable(UUID, BIGINT, BIGINT, BIGINT, BIGINT, BIGINT, BIGINT);
DROP FUNCTION story_tally(TEXT, BOOLEAN, TEXT, TEXT, INTEGER);
DROP FUNCTION story_reachable(UUID, TEXT, TEXT, BOOLEAN, UUID, BOOLEAN, UUID[]);

ALTER TABLE fanfics DROP COLUMN author_hidden;
