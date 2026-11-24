-- +goose Up
ALTER TABLE fanfic_pairings DROP CONSTRAINT fanfic_pairings_kind_check;
ALTER TABLE fanfic_pairings ADD CONSTRAINT fanfic_pairings_kind_check CHECK (kind IN ('romantic', 'platonic', 'other'));

ALTER TABLE pairings DROP CONSTRAINT pairings_kind_check;
ALTER TABLE pairings ADD CONSTRAINT pairings_kind_check CHECK (kind IN ('romantic', 'platonic', 'other'));

-- +goose Down
DELETE FROM pairings WHERE kind = 'other';
ALTER TABLE pairings DROP CONSTRAINT pairings_kind_check;
ALTER TABLE pairings ADD CONSTRAINT pairings_kind_check CHECK (kind IN ('romantic', 'platonic'));

DELETE FROM fanfic_pairings WHERE kind = 'other';
ALTER TABLE fanfic_pairings DROP CONSTRAINT fanfic_pairings_kind_check;
ALTER TABLE fanfic_pairings ADD CONSTRAINT fanfic_pairings_kind_check CHECK (kind IN ('romantic', 'platonic'));
