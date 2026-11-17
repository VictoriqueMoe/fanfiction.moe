-- +goose Up
CREATE TABLE character_pairing_counts (
    character_id UUID NOT NULL,
    partner_id UUID NOT NULL,
    kind TEXT NOT NULL,
    story_count INTEGER NOT NULL,
    PRIMARY KEY (character_id, partner_id, kind)
);

CREATE INDEX idx_character_pairing_counts_popular ON character_pairing_counts (character_id, story_count DESC, partner_id, kind);

ALTER TABLE fanfics ADD COLUMN pairing_keys TEXT[] NOT NULL DEFAULT '{}';

-- +goose StatementBegin
CREATE FUNCTION story_pairing_keys(story UUID) RETURNS TEXT[] AS $$
    SELECT ARRAY(
        SELECT DISTINCT me.character_id::text || ':' || other.character_id::text || ':' || p.kind
        FROM fanfic_pairing_characters me
        JOIN fanfic_pairings p ON p.fanfic_id = me.fanfic_id AND p.position = me.position
        JOIN fanfic_pairing_characters other
          ON other.fanfic_id = me.fanfic_id AND other.position = me.position AND other.character_id <> me.character_id
        WHERE me.fanfic_id = story
        ORDER BY 1
    )
$$ LANGUAGE sql STABLE;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION fanfics_count_pairings() RETURNS TRIGGER AS $$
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
CREATE FUNCTION fanfic_pairings_refresh_keys() RETURNS TRIGGER AS $$
DECLARE
    story UUID;
BEGIN
    IF TG_OP = 'DELETE' THEN
        story := OLD.fanfic_id;
    ELSE
        story := NEW.fanfic_id;
    END IF;

    UPDATE fanfics f
    SET pairing_keys = story_pairing_keys(f.id)
    WHERE f.id = story AND f.pairing_keys IS DISTINCT FROM story_pairing_keys(f.id);

    IF TG_OP = 'UPDATE' AND OLD.fanfic_id <> NEW.fanfic_id THEN
        UPDATE fanfics f
        SET pairing_keys = story_pairing_keys(f.id)
        WHERE f.id = OLD.fanfic_id AND f.pairing_keys IS DISTINCT FROM story_pairing_keys(f.id);
    END IF;

    RETURN NULL;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

UPDATE fanfics f
SET pairing_keys = story_pairing_keys(f.id)
WHERE EXISTS (SELECT 1 FROM fanfic_pairing_characters pc WHERE pc.fanfic_id = f.id);

INSERT INTO character_pairing_counts (character_id, partner_id, kind, story_count)
SELECT split_part(pairing, ':', 1)::uuid, split_part(pairing, ':', 2)::uuid, split_part(pairing, ':', 3), COUNT(*)
FROM fanfics f
CROSS JOIN LATERAL unnest(f.pairing_keys) AS pairing
WHERE f.status <> 'draft'
GROUP BY pairing;

CREATE TRIGGER fanfics_write_pairing_counts_added
    AFTER INSERT ON fanfics
    FOR EACH ROW EXECUTE FUNCTION fanfics_count_pairings();

CREATE TRIGGER fanfics_write_pairing_counts_changed
    AFTER UPDATE OF status, pairing_keys ON fanfics
    FOR EACH ROW
    WHEN (OLD.status IS DISTINCT FROM NEW.status OR OLD.pairing_keys IS DISTINCT FROM NEW.pairing_keys)
    EXECUTE FUNCTION fanfics_count_pairings();

CREATE TRIGGER fanfics_write_pairing_counts_removed
    AFTER DELETE ON fanfics
    FOR EACH ROW EXECUTE FUNCTION fanfics_count_pairings();

CREATE CONSTRAINT TRIGGER fanfic_pairing_characters_refresh_keys
    AFTER INSERT OR UPDATE OR DELETE ON fanfic_pairing_characters
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION fanfic_pairings_refresh_keys();

CREATE CONSTRAINT TRIGGER fanfic_pairings_refresh_keys
    AFTER UPDATE OF kind ON fanfic_pairings
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW EXECUTE FUNCTION fanfic_pairings_refresh_keys();

-- +goose Down
DROP TRIGGER fanfic_pairings_refresh_keys ON fanfic_pairings;
DROP TRIGGER fanfic_pairing_characters_refresh_keys ON fanfic_pairing_characters;
DROP TRIGGER fanfics_write_pairing_counts_removed ON fanfics;
DROP TRIGGER fanfics_write_pairing_counts_changed ON fanfics;
DROP TRIGGER fanfics_write_pairing_counts_added ON fanfics;

DROP FUNCTION fanfic_pairings_refresh_keys();
DROP FUNCTION fanfics_count_pairings();
DROP FUNCTION story_pairing_keys(UUID);

ALTER TABLE fanfics DROP COLUMN pairing_keys;

DROP TABLE character_pairing_counts;
