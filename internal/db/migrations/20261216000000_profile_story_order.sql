-- +goose Up
ALTER TABLE fanfics
    ADD COLUMN profile_position INTEGER;

UPDATE fanfics f
SET profile_position = ordered.n
FROM (
    SELECT id, ROW_NUMBER() OVER (PARTITION BY user_id ORDER BY COALESCE(published_at, created_at), id)::int AS n
    FROM fanfics
) ordered
WHERE f.id = ordered.id;

ALTER TABLE fanfics
    ALTER COLUMN profile_position SET NOT NULL,
    ADD CHECK (profile_position >= 1),
    ADD UNIQUE (user_id, profile_position) DEFERRABLE INITIALLY DEFERRED;

-- +goose Down
ALTER TABLE fanfics
    DROP COLUMN profile_position;
