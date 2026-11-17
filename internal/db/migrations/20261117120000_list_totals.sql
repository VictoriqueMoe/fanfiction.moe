-- +goose Up
CREATE TABLE row_counts (
    name TEXT PRIMARY KEY,
    total BIGINT NOT NULL
);

-- +goose StatementBegin
CREATE FUNCTION row_counts_follow() RETURNS TRIGGER AS $$
DECLARE
    keyed TEXT := COALESCE(NULLIF(TG_ARGV[1], ''), '''''');
    moved TEXT;
BEGIN
    moved := CASE TG_OP
        WHEN 'INSERT' THEN format('SELECT (%s)::text AS key, 1 AS delta FROM added_rows', keyed)
        WHEN 'DELETE' THEN format('SELECT (%s)::text AS key, -1 AS delta FROM removed_rows', keyed)
        ELSE format('SELECT (%1$s)::text AS key, 1 AS delta FROM added_rows UNION ALL SELECT (%1$s)::text, -1 FROM removed_rows', keyed)
    END;

    EXECUTE format(
        'INSERT INTO row_counts AS t (name, total)
         SELECT counted.name, SUM(counted.delta)
         FROM (
             SELECT %1$L || '':'' || moved.key AS name, moved.delta FROM (%2$s) moved
             UNION ALL
             SELECT %1$L || '':'', moved.delta FROM (%2$s) moved WHERE %3$L <> ''''
         ) counted
         GROUP BY counted.name
         HAVING SUM(counted.delta) <> 0
         ORDER BY counted.name
         ON CONFLICT (name) DO UPDATE SET total = t.total + EXCLUDED.total',
        TG_ARGV[0], moved, TG_ARGV[1]);

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

INSERT INTO row_counts (name, total)
SELECT 'users:', COUNT(*) FROM users
UNION ALL
SELECT 'suggestions:', COUNT(*) FROM suggestions
UNION ALL
SELECT 'suggestions:' || status, COUNT(*) FROM suggestions GROUP BY status
UNION ALL
SELECT 'reports:', COUNT(*) FROM reports
UNION ALL
SELECT 'reports:' || status, COUNT(*) FROM reports GROUP BY status
UNION ALL
SELECT 'audit_log:', COUNT(*) FROM audit_log
UNION ALL
SELECT 'audit_log:' || action, COUNT(*) FROM audit_log GROUP BY action
UNION ALL
SELECT 'universes:' || CASE WHEN deleted_at IS NULL THEN 'live' ELSE 'deleted' END, COUNT(*) FROM universes
GROUP BY CASE WHEN deleted_at IS NULL THEN 'live' ELSE 'deleted' END;

CREATE TRIGGER users_row_count_added AFTER INSERT ON users REFERENCING NEW TABLE AS added_rows
    FOR EACH STATEMENT EXECUTE FUNCTION row_counts_follow('users', '');
CREATE TRIGGER users_row_count_removed AFTER DELETE ON users REFERENCING OLD TABLE AS removed_rows
    FOR EACH STATEMENT EXECUTE FUNCTION row_counts_follow('users', '');

CREATE TRIGGER suggestions_row_count_added AFTER INSERT ON suggestions REFERENCING NEW TABLE AS added_rows
    FOR EACH STATEMENT EXECUTE FUNCTION row_counts_follow('suggestions', 'status');
CREATE TRIGGER suggestions_row_count_removed AFTER DELETE ON suggestions REFERENCING OLD TABLE AS removed_rows
    FOR EACH STATEMENT EXECUTE FUNCTION row_counts_follow('suggestions', 'status');
CREATE TRIGGER suggestions_row_count_changed AFTER UPDATE ON suggestions
    REFERENCING OLD TABLE AS removed_rows NEW TABLE AS added_rows
    FOR EACH STATEMENT EXECUTE FUNCTION row_counts_follow('suggestions', 'status');

CREATE TRIGGER reports_row_count_added AFTER INSERT ON reports REFERENCING NEW TABLE AS added_rows
    FOR EACH STATEMENT EXECUTE FUNCTION row_counts_follow('reports', 'status');
CREATE TRIGGER reports_row_count_removed AFTER DELETE ON reports REFERENCING OLD TABLE AS removed_rows
    FOR EACH STATEMENT EXECUTE FUNCTION row_counts_follow('reports', 'status');
CREATE TRIGGER reports_row_count_changed AFTER UPDATE ON reports
    REFERENCING OLD TABLE AS removed_rows NEW TABLE AS added_rows
    FOR EACH STATEMENT EXECUTE FUNCTION row_counts_follow('reports', 'status');

CREATE TRIGGER audit_log_row_count_added AFTER INSERT ON audit_log REFERENCING NEW TABLE AS added_rows
    FOR EACH STATEMENT EXECUTE FUNCTION row_counts_follow('audit_log', 'action');
CREATE TRIGGER audit_log_row_count_removed AFTER DELETE ON audit_log REFERENCING OLD TABLE AS removed_rows
    FOR EACH STATEMENT EXECUTE FUNCTION row_counts_follow('audit_log', 'action');
CREATE TRIGGER audit_log_row_count_changed AFTER UPDATE ON audit_log
    REFERENCING OLD TABLE AS removed_rows NEW TABLE AS added_rows
    FOR EACH STATEMENT EXECUTE FUNCTION row_counts_follow('audit_log', 'action');

CREATE TRIGGER universes_row_count_added AFTER INSERT ON universes REFERENCING NEW TABLE AS added_rows
    FOR EACH STATEMENT EXECUTE FUNCTION row_counts_follow('universes', 'CASE WHEN deleted_at IS NULL THEN ''live'' ELSE ''deleted'' END');
CREATE TRIGGER universes_row_count_removed AFTER DELETE ON universes REFERENCING OLD TABLE AS removed_rows
    FOR EACH STATEMENT EXECUTE FUNCTION row_counts_follow('universes', 'CASE WHEN deleted_at IS NULL THEN ''live'' ELSE ''deleted'' END');
CREATE TRIGGER universes_row_count_changed AFTER UPDATE ON universes
    REFERENCING OLD TABLE AS removed_rows NEW TABLE AS added_rows
    FOR EACH STATEMENT EXECUTE FUNCTION row_counts_follow('universes', 'CASE WHEN deleted_at IS NULL THEN ''live'' ELSE ''deleted'' END');

CREATE INDEX idx_audit_log_user_target ON audit_log (target_id, created_at DESC) WHERE target_type = 'user';

CREATE INDEX idx_categories_unreviewed ON categories (created_at, id)
    WHERE kind = 'media' AND status = 'unreviewed' AND merged_into IS NULL;
CREATE INDEX idx_characters_unreviewed ON characters (created_at, id)
    WHERE status = 'unreviewed' AND merged_into IS NULL AND NOT is_original;

-- +goose Down
DROP INDEX idx_characters_unreviewed;
DROP INDEX idx_categories_unreviewed;
DROP INDEX idx_audit_log_user_target;

DROP TRIGGER universes_row_count_changed ON universes;
DROP TRIGGER universes_row_count_removed ON universes;
DROP TRIGGER universes_row_count_added ON universes;
DROP TRIGGER audit_log_row_count_changed ON audit_log;
DROP TRIGGER audit_log_row_count_removed ON audit_log;
DROP TRIGGER audit_log_row_count_added ON audit_log;
DROP TRIGGER reports_row_count_changed ON reports;
DROP TRIGGER reports_row_count_removed ON reports;
DROP TRIGGER reports_row_count_added ON reports;
DROP TRIGGER suggestions_row_count_changed ON suggestions;
DROP TRIGGER suggestions_row_count_removed ON suggestions;
DROP TRIGGER suggestions_row_count_added ON suggestions;
DROP TRIGGER users_row_count_removed ON users;
DROP TRIGGER users_row_count_added ON users;

DROP FUNCTION row_counts_follow();
DROP TABLE row_counts;
