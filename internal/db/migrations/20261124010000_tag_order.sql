-- +goose Up
ALTER TABLE fanfic_tags ADD COLUMN sort_order SMALLINT NOT NULL DEFAULT 0;

UPDATE fanfic_tags ft
SET sort_order = ranked.sort_order
FROM (
    SELECT t.fanfic_id, t.tag_id, (row_number() OVER (PARTITION BY t.fanfic_id ORDER BY tg.name) - 1)::smallint AS sort_order
    FROM fanfic_tags t
    JOIN tags tg ON tg.id = t.tag_id
) ranked
WHERE ft.fanfic_id = ranked.fanfic_id AND ft.tag_id = ranked.tag_id AND ranked.sort_order <> 0;

-- +goose Down
ALTER TABLE fanfic_tags DROP COLUMN sort_order;
