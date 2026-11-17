-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION fanfics_count_reactions() RETURNS TRIGGER AS $$
BEGIN
    PERFORM 1 FROM fanfics f
    WHERE f.id IN (SELECT changed.fanfic_id FROM changed)
    ORDER BY f.id FOR NO KEY UPDATE;

    EXECUTE format(
        'UPDATE fanfics f SET %1$I = f.%1$I + counted.delta
         FROM (SELECT changed.fanfic_id, COUNT(*)::int * %2$s AS delta FROM changed GROUP BY changed.fanfic_id) counted
         WHERE f.id = counted.fanfic_id',
        TG_ARGV[0], TG_ARGV[1]);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION fanfic_chapter_comments_count_all() RETURNS TRIGGER AS $$
BEGIN
    PERFORM 1 FROM fanfic_chapters ch
    WHERE ch.id IN (SELECT changed.chapter_id FROM changed)
    ORDER BY ch.id FOR NO KEY UPDATE;

    EXECUTE format(
        'UPDATE fanfic_chapters ch SET comment_count = ch.comment_count + counted.delta
         FROM (SELECT changed.chapter_id, COUNT(*)::int * %1$s AS delta FROM changed GROUP BY changed.chapter_id) counted
         WHERE ch.id = counted.chapter_id',
        TG_ARGV[0]);

    PERFORM 1 FROM fanfics f
    WHERE f.id IN (SELECT changed.fanfic_id FROM changed)
    ORDER BY f.id FOR NO KEY UPDATE;

    EXECUTE format(
        'UPDATE fanfics f SET comment_count = f.comment_count + counted.delta
         FROM (SELECT changed.fanfic_id, COUNT(*)::int * %1$s AS delta FROM changed GROUP BY changed.fanfic_id) counted
         WHERE f.id = counted.fanfic_id',
        TG_ARGV[0]);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

DROP TRIGGER kudos_count_update ON kudos;
DROP TRIGGER bookmark_count_update ON bookmarks;
DROP TRIGGER fanfic_comments_count_update ON fanfic_comments;
DROP TRIGGER fanfic_chapter_comments_count_update ON fanfic_chapter_comments;
DROP FUNCTION kudos_count();
DROP FUNCTION bookmark_count();
DROP FUNCTION fanfic_comments_count();
DROP FUNCTION fanfic_chapter_comments_count();

CREATE TRIGGER kudos_count_added
    AFTER INSERT ON kudos REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION fanfics_count_reactions('kudos_count', '1');

CREATE TRIGGER kudos_count_removed
    AFTER DELETE ON kudos REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION fanfics_count_reactions('kudos_count', '-1');

CREATE TRIGGER bookmarks_count_added
    AFTER INSERT ON bookmarks REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION fanfics_count_reactions('bookmark_count', '1');

CREATE TRIGGER bookmarks_count_removed
    AFTER DELETE ON bookmarks REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION fanfics_count_reactions('bookmark_count', '-1');

CREATE TRIGGER fanfic_comments_count_added
    AFTER INSERT ON fanfic_comments REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION fanfics_count_reactions('comment_count', '1');

CREATE TRIGGER fanfic_comments_count_removed
    AFTER DELETE ON fanfic_comments REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION fanfics_count_reactions('comment_count', '-1');

CREATE TRIGGER fanfic_chapter_comments_count_added
    AFTER INSERT ON fanfic_chapter_comments REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION fanfic_chapter_comments_count_all('1');

CREATE TRIGGER fanfic_chapter_comments_count_removed
    AFTER DELETE ON fanfic_chapter_comments REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION fanfic_chapter_comments_count_all('-1');

CREATE TABLE comment_thread_counts (
    thread TEXT NOT NULL,
    target_id UUID NOT NULL,
    root_count INTEGER NOT NULL,
    comment_count INTEGER NOT NULL,
    PRIMARY KEY (thread, target_id)
);

-- +goose StatementBegin
CREATE FUNCTION comments_count_threads() RETURNS TRIGGER AS $$
BEGIN
    EXECUTE format(
        'INSERT INTO comment_thread_counts AS t (thread, target_id, root_count, comment_count)
         SELECT %1$L, changed.%2$I,
                COUNT(*) FILTER (WHERE changed.parent_id IS NULL)::int * %3$s,
                COUNT(*)::int * %3$s
         FROM changed
         GROUP BY changed.%2$I
         ORDER BY changed.%2$I
         ON CONFLICT (thread, target_id) DO UPDATE
         SET root_count = t.root_count + EXCLUDED.root_count, comment_count = t.comment_count + EXCLUDED.comment_count',
        TG_TABLE_NAME, TG_ARGV[0], TG_ARGV[1]);

    IF TG_OP = 'DELETE' THEN
        EXECUTE format(
            'DELETE FROM comment_thread_counts t
             WHERE t.thread = %1$L AND t.comment_count <= 0
               AND t.target_id IN (SELECT changed.%2$I FROM changed)',
            TG_TABLE_NAME, TG_ARGV[0]);
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

INSERT INTO comment_thread_counts (thread, target_id, root_count, comment_count)
SELECT 'fanfic_comments', fanfic_id, COUNT(*) FILTER (WHERE parent_id IS NULL), COUNT(*) FROM fanfic_comments GROUP BY fanfic_id
UNION ALL
SELECT 'fanfic_chapter_comments', chapter_id, COUNT(*) FILTER (WHERE parent_id IS NULL), COUNT(*) FROM fanfic_chapter_comments GROUP BY chapter_id
UNION ALL
SELECT 'universe_comments', category_id, COUNT(*) FILTER (WHERE parent_id IS NULL), COUNT(*) FROM universe_comments GROUP BY category_id
UNION ALL
SELECT 'lore_page_comments', lore_page_id, COUNT(*) FILTER (WHERE parent_id IS NULL), COUNT(*) FROM lore_page_comments GROUP BY lore_page_id
UNION ALL
SELECT 'character_comments', character_id, COUNT(*) FILTER (WHERE parent_id IS NULL), COUNT(*) FROM character_comments GROUP BY character_id
UNION ALL
SELECT 'announcement_comments', announcement_id, COUNT(*) FILTER (WHERE parent_id IS NULL), COUNT(*) FROM announcement_comments GROUP BY announcement_id
UNION ALL
SELECT 'suggestion_comments', suggestion_id, COUNT(*) FILTER (WHERE parent_id IS NULL), COUNT(*) FROM suggestion_comments GROUP BY suggestion_id;

CREATE TRIGGER fanfic_comments_thread_added AFTER INSERT ON fanfic_comments REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION comments_count_threads('fanfic_id', '1');
CREATE TRIGGER fanfic_comments_thread_removed AFTER DELETE ON fanfic_comments REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION comments_count_threads('fanfic_id', '-1');
CREATE TRIGGER fanfic_chapter_comments_thread_added AFTER INSERT ON fanfic_chapter_comments REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION comments_count_threads('chapter_id', '1');
CREATE TRIGGER fanfic_chapter_comments_thread_removed AFTER DELETE ON fanfic_chapter_comments REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION comments_count_threads('chapter_id', '-1');
CREATE TRIGGER universe_comments_thread_added AFTER INSERT ON universe_comments REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION comments_count_threads('category_id', '1');
CREATE TRIGGER universe_comments_thread_removed AFTER DELETE ON universe_comments REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION comments_count_threads('category_id', '-1');
CREATE TRIGGER lore_page_comments_thread_added AFTER INSERT ON lore_page_comments REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION comments_count_threads('lore_page_id', '1');
CREATE TRIGGER lore_page_comments_thread_removed AFTER DELETE ON lore_page_comments REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION comments_count_threads('lore_page_id', '-1');
CREATE TRIGGER character_comments_thread_added AFTER INSERT ON character_comments REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION comments_count_threads('character_id', '1');
CREATE TRIGGER character_comments_thread_removed AFTER DELETE ON character_comments REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION comments_count_threads('character_id', '-1');
CREATE TRIGGER announcement_comments_thread_added AFTER INSERT ON announcement_comments REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION comments_count_threads('announcement_id', '1');
CREATE TRIGGER announcement_comments_thread_removed AFTER DELETE ON announcement_comments REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION comments_count_threads('announcement_id', '-1');
CREATE TRIGGER suggestion_comments_thread_added AFTER INSERT ON suggestion_comments REFERENCING NEW TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION comments_count_threads('suggestion_id', '1');
CREATE TRIGGER suggestion_comments_thread_removed AFTER DELETE ON suggestion_comments REFERENCING OLD TABLE AS changed
    FOR EACH STATEMENT EXECUTE FUNCTION comments_count_threads('suggestion_id', '-1');

CREATE INDEX idx_fanfic_comments_roots ON fanfic_comments (fanfic_id, user_id) WHERE parent_id IS NULL;
CREATE INDEX idx_fanfic_chapter_comments_roots ON fanfic_chapter_comments (chapter_id, user_id) WHERE parent_id IS NULL;
CREATE INDEX idx_universe_comments_roots ON universe_comments (category_id, user_id) WHERE parent_id IS NULL;
CREATE INDEX idx_lore_page_comments_roots ON lore_page_comments (lore_page_id, user_id) WHERE parent_id IS NULL;
CREATE INDEX idx_character_comments_roots ON character_comments (character_id, user_id) WHERE parent_id IS NULL;
CREATE INDEX idx_announcement_comments_roots ON announcement_comments (announcement_id, user_id) WHERE parent_id IS NULL;
CREATE INDEX idx_suggestion_comments_roots ON suggestion_comments (suggestion_id, user_id) WHERE parent_id IS NULL;

-- +goose Down
DROP INDEX idx_suggestion_comments_roots;
DROP INDEX idx_announcement_comments_roots;
DROP INDEX idx_character_comments_roots;
DROP INDEX idx_lore_page_comments_roots;
DROP INDEX idx_universe_comments_roots;
DROP INDEX idx_fanfic_chapter_comments_roots;
DROP INDEX idx_fanfic_comments_roots;

DROP TRIGGER suggestion_comments_thread_removed ON suggestion_comments;
DROP TRIGGER suggestion_comments_thread_added ON suggestion_comments;
DROP TRIGGER announcement_comments_thread_removed ON announcement_comments;
DROP TRIGGER announcement_comments_thread_added ON announcement_comments;
DROP TRIGGER character_comments_thread_removed ON character_comments;
DROP TRIGGER character_comments_thread_added ON character_comments;
DROP TRIGGER lore_page_comments_thread_removed ON lore_page_comments;
DROP TRIGGER lore_page_comments_thread_added ON lore_page_comments;
DROP TRIGGER universe_comments_thread_removed ON universe_comments;
DROP TRIGGER universe_comments_thread_added ON universe_comments;
DROP TRIGGER fanfic_chapter_comments_thread_removed ON fanfic_chapter_comments;
DROP TRIGGER fanfic_chapter_comments_thread_added ON fanfic_chapter_comments;
DROP TRIGGER fanfic_comments_thread_removed ON fanfic_comments;
DROP TRIGGER fanfic_comments_thread_added ON fanfic_comments;
DROP FUNCTION comments_count_threads();
DROP TABLE comment_thread_counts;

DROP TRIGGER fanfic_chapter_comments_count_removed ON fanfic_chapter_comments;
DROP TRIGGER fanfic_chapter_comments_count_added ON fanfic_chapter_comments;
DROP TRIGGER fanfic_comments_count_removed ON fanfic_comments;
DROP TRIGGER fanfic_comments_count_added ON fanfic_comments;
DROP TRIGGER bookmarks_count_removed ON bookmarks;
DROP TRIGGER bookmarks_count_added ON bookmarks;
DROP TRIGGER kudos_count_removed ON kudos;
DROP TRIGGER kudos_count_added ON kudos;
DROP FUNCTION fanfic_chapter_comments_count_all();
DROP FUNCTION fanfics_count_reactions();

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
CREATE FUNCTION fanfic_comments_count() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        UPDATE fanfics SET comment_count = comment_count + 1 WHERE id = NEW.fanfic_id;
        RETURN NEW;
    END IF;

    UPDATE fanfics SET comment_count = GREATEST(comment_count - 1, 0) WHERE id = OLD.fanfic_id;
    RETURN OLD;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER fanfic_comments_count_update
    AFTER INSERT OR DELETE ON fanfic_comments
    FOR EACH ROW EXECUTE FUNCTION fanfic_comments_count();

-- +goose StatementBegin
CREATE FUNCTION fanfic_chapter_comments_count() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        UPDATE fanfic_chapters SET comment_count = comment_count + 1 WHERE id = NEW.chapter_id;
        UPDATE fanfics SET comment_count = comment_count + 1 WHERE id = NEW.fanfic_id;
        RETURN NEW;
    END IF;

    UPDATE fanfic_chapters SET comment_count = GREATEST(comment_count - 1, 0) WHERE id = OLD.chapter_id;
    UPDATE fanfics SET comment_count = GREATEST(comment_count - 1, 0) WHERE id = OLD.fanfic_id;
    RETURN OLD;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

CREATE TRIGGER fanfic_chapter_comments_count_update
    AFTER INSERT OR DELETE ON fanfic_chapter_comments
    FOR EACH ROW EXECUTE FUNCTION fanfic_chapter_comments_count();
