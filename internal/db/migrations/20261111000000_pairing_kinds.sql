-- +goose Up
CREATE TABLE fanfic_pairings (
    fanfic_id UUID NOT NULL REFERENCES fanfics(id) ON DELETE CASCADE,
    position SMALLINT NOT NULL CHECK (position >= 0),
    kind TEXT NOT NULL CHECK (kind IN ('romantic', 'platonic')),
    side BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (fanfic_id, position)
);

CREATE TABLE fanfic_pairing_characters (
    fanfic_id UUID NOT NULL,
    position SMALLINT NOT NULL,
    character_id UUID NOT NULL,
    PRIMARY KEY (fanfic_id, position, character_id),
    FOREIGN KEY (fanfic_id, position) REFERENCES fanfic_pairings (fanfic_id, position) ON DELETE CASCADE,
    FOREIGN KEY (fanfic_id, character_id) REFERENCES fanfic_characters (fanfic_id, character_id) ON DELETE CASCADE ON UPDATE CASCADE
);

CREATE INDEX idx_fanfic_pairing_characters_character_id ON fanfic_pairing_characters (character_id);

INSERT INTO fanfic_pairings (fanfic_id, position, kind)
SELECT fanfic_id, pairing_group, 'romantic' FROM fanfic_characters WHERE pairing_group IS NOT NULL
UNION
SELECT fanfic_id, pairing_group, 'romantic' FROM pending_characters WHERE pairing_group IS NOT NULL;

INSERT INTO fanfic_pairing_characters (fanfic_id, position, character_id)
SELECT fanfic_id, pairing_group, character_id FROM fanfic_characters WHERE pairing_group IS NOT NULL;

ALTER TABLE pending_characters ADD COLUMN pairings SMALLINT[] NOT NULL DEFAULT '{}';
UPDATE pending_characters SET pairings = ARRAY[pairing_group] WHERE pairing_group IS NOT NULL;
ALTER TABLE pending_characters DROP COLUMN pairing_group;
ALTER TABLE fanfic_characters DROP COLUMN pairing_group;

ALTER TABLE pairings ADD COLUMN kind TEXT NOT NULL DEFAULT 'romantic' CHECK (kind IN ('romantic', 'platonic'));
ALTER TABLE pairings DROP CONSTRAINT pairings_first_character_id_second_character_id_key;
ALTER TABLE pairings ADD CONSTRAINT pairings_first_character_id_second_character_id_kind_key UNIQUE (first_character_id, second_character_id, kind);

-- +goose Down
DELETE FROM pairings WHERE kind <> 'romantic';
ALTER TABLE pairings DROP CONSTRAINT pairings_first_character_id_second_character_id_kind_key;
ALTER TABLE pairings ADD CONSTRAINT pairings_first_character_id_second_character_id_key UNIQUE (first_character_id, second_character_id);
ALTER TABLE pairings DROP COLUMN kind;

ALTER TABLE fanfic_characters ADD COLUMN pairing_group SMALLINT CHECK (pairing_group IN (0, 1));
UPDATE fanfic_characters fc SET pairing_group = first.position
FROM (SELECT pc.fanfic_id, pc.character_id, MIN(pc.position) AS position
      FROM fanfic_pairing_characters pc
      JOIN fanfic_pairings p ON p.fanfic_id = pc.fanfic_id AND p.position = pc.position
      WHERE p.kind = 'romantic' AND pc.position IN (0, 1)
      GROUP BY pc.fanfic_id, pc.character_id) AS first
WHERE fc.fanfic_id = first.fanfic_id AND fc.character_id = first.character_id;

ALTER TABLE pending_characters ADD COLUMN pairing_group SMALLINT CHECK (pairing_group IN (0, 1));
UPDATE pending_characters SET pairing_group = pairings[1] WHERE pairings[1] IN (0, 1);
ALTER TABLE pending_characters DROP COLUMN pairings;

DROP TABLE fanfic_pairing_characters;
DROP TABLE fanfic_pairings;
