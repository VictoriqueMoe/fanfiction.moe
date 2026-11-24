-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION plain_text_to_html(source TEXT) RETURNS TEXT
LANGUAGE sql IMMUTABLE AS $$
    SELECT COALESCE(string_agg('<p>' || replace(btrim(paragraph, E' \t\r\n'), E'\n', '<br>') || '</p>', '' ORDER BY position), '')
    FROM regexp_split_to_table(
        replace(replace(replace(replace(replace(replace(source, E'\r\n', E'\n'), '&', '&amp;'), '<', '&lt;'), '>', '&gt;'), '"', '&#34;'), '''', '&#39;'),
        '\n[ \t]*\n\s*'
    ) WITH ORDINALITY AS split(paragraph, position)
    WHERE btrim(paragraph, E' \t\r\n') <> ''
$$;
-- +goose StatementEnd

ALTER TABLE bookmarks DROP CONSTRAINT bookmarks_notes_check;

ALTER TABLE characters DROP CONSTRAINT characters_description_check;

ALTER TABLE series DROP CONSTRAINT series_summary_check;

ALTER TABLE reports
    DROP CONSTRAINT reports_reason_check,
    DROP CONSTRAINT reports_resolution_comment_check,
    ADD CONSTRAINT reports_reason_check CHECK (btrim(reason) <> '');

UPDATE fanfic_comments SET body = plain_text_to_html(body) WHERE body <> '';
UPDATE fanfic_chapter_comments SET body = plain_text_to_html(body) WHERE body <> '';
UPDATE universe_comments SET body = plain_text_to_html(body) WHERE body <> '';
UPDATE lore_page_comments SET body = plain_text_to_html(body) WHERE body <> '';
UPDATE character_comments SET body = plain_text_to_html(body) WHERE body <> '';
UPDATE announcement_comments SET body = plain_text_to_html(body) WHERE body <> '';
UPDATE suggestion_comments SET body = plain_text_to_html(body) WHERE body <> '';
UPDATE suggestions SET body = plain_text_to_html(body);
UPDATE chat_messages SET body = plain_text_to_html(body) WHERE body <> '';
UPDATE bookmarks SET notes = plain_text_to_html(notes) WHERE notes <> '';
UPDATE users SET bio = plain_text_to_html(bio) WHERE bio <> '';
UPDATE characters SET description = plain_text_to_html(description) WHERE description <> '';
UPDATE fanfics SET summary = plain_text_to_html(summary), notes = plain_text_to_html(notes) WHERE summary <> '' OR notes <> '';
UPDATE fanfic_chapters
SET notes_before = plain_text_to_html(notes_before), notes_after = plain_text_to_html(notes_after)
WHERE notes_before <> '' OR notes_after <> '';
UPDATE series SET summary = plain_text_to_html(summary) WHERE summary <> '';
UPDATE universes SET overview = plain_text_to_html(overview) WHERE overview <> '';
UPDATE reports
SET reason = plain_text_to_html(reason), resolution_comment = plain_text_to_html(resolution_comment);

DROP FUNCTION plain_text_to_html(TEXT);

DROP INDEX idx_fanfics_summary_trgm;

ALTER TABLE fanfics ADD COLUMN summary_text TEXT GENERATED ALWAYS AS (
    replace(replace(replace(replace(replace(
        regexp_replace(summary, '<[^>]*>', ' ', 'g'),
        '&lt;', '<'), '&gt;', '>'), '&#34;', '"'), '&#39;', ''''), '&amp;', '&')
) STORED;

CREATE INDEX idx_fanfics_summary_trgm ON fanfics USING GIN (summary_text gin_trgm_ops) WITH (fastupdate = off);

-- +goose Down
DROP INDEX idx_fanfics_summary_trgm;

ALTER TABLE fanfics DROP COLUMN summary_text;

CREATE INDEX idx_fanfics_summary_trgm ON fanfics USING GIN (summary gin_trgm_ops) WITH (fastupdate = off);

-- +goose StatementBegin
CREATE FUNCTION html_to_plain_text(source TEXT) RETURNS TEXT
LANGUAGE sql IMMUTABLE AS $$
    SELECT btrim(
        replace(replace(replace(replace(replace(
            regexp_replace(
                regexp_replace(regexp_replace(source, '<br\s*/?>', E'\n', 'gi'), '</(p|li|blockquote)>', E'\n\n', 'gi'),
                '<[^>]*>', '', 'g'
            ),
            '&lt;', '<'), '&gt;', '>'), '&#34;', '"'), '&#39;', ''''), '&amp;', '&'),
        E' \t\r\n'
    )
$$;
-- +goose StatementEnd

UPDATE fanfic_comments SET body = html_to_plain_text(body) WHERE body <> '';
UPDATE fanfic_chapter_comments SET body = html_to_plain_text(body) WHERE body <> '';
UPDATE universe_comments SET body = html_to_plain_text(body) WHERE body <> '';
UPDATE lore_page_comments SET body = html_to_plain_text(body) WHERE body <> '';
UPDATE character_comments SET body = html_to_plain_text(body) WHERE body <> '';
UPDATE announcement_comments SET body = html_to_plain_text(body) WHERE body <> '';
UPDATE suggestion_comments SET body = html_to_plain_text(body) WHERE body <> '';
UPDATE suggestions SET body = html_to_plain_text(body);
UPDATE chat_messages SET body = html_to_plain_text(body) WHERE body <> '';
UPDATE bookmarks SET notes = left(html_to_plain_text(notes), 5000) WHERE notes <> '';
UPDATE users SET bio = html_to_plain_text(bio) WHERE bio <> '';
UPDATE characters SET description = left(html_to_plain_text(description), 500) WHERE description <> '';
UPDATE fanfics SET summary = html_to_plain_text(summary), notes = html_to_plain_text(notes) WHERE summary <> '' OR notes <> '';
UPDATE fanfic_chapters
SET notes_before = html_to_plain_text(notes_before), notes_after = html_to_plain_text(notes_after)
WHERE notes_before <> '' OR notes_after <> '';
UPDATE series SET summary = left(html_to_plain_text(summary), 2000) WHERE summary <> '';
UPDATE universes SET overview = html_to_plain_text(overview) WHERE overview <> '';
UPDATE reports
SET reason = left(html_to_plain_text(reason), 2000), resolution_comment = left(html_to_plain_text(resolution_comment), 2000);

DROP FUNCTION html_to_plain_text(TEXT);

ALTER TABLE reports
    DROP CONSTRAINT reports_reason_check,
    ADD CONSTRAINT reports_reason_check CHECK (btrim(reason) <> '' AND char_length(reason) <= 2000),
    ADD CONSTRAINT reports_resolution_comment_check CHECK (char_length(resolution_comment) <= 2000);

ALTER TABLE series ADD CONSTRAINT series_summary_check CHECK (char_length(summary) <= 2000);

ALTER TABLE characters ADD CONSTRAINT characters_description_check CHECK (char_length(description) <= 500);

ALTER TABLE bookmarks ADD CONSTRAINT bookmarks_notes_check CHECK (char_length(notes) <= 5000);
