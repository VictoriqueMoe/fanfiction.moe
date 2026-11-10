-- +goose Up
ALTER TABLE characters ALTER COLUMN category_id DROP NOT NULL;
ALTER TABLE characters ADD CONSTRAINT characters_home_check CHECK (category_id IS NOT NULL OR is_original);

UPDATE characters ch
SET category_id = NULL
FROM categories c
WHERE c.id = ch.category_id
  AND c.kind = 'media'
  AND ch.is_original
  AND NOT EXISTS (SELECT 1 FROM external_titles et WHERE et.category_id = c.id);

DELETE FROM categories c
WHERE c.kind = 'media'
  AND NOT EXISTS (SELECT 1 FROM external_titles et WHERE et.category_id = c.id);

UPDATE fanfic_categories fc
SET position = 0
WHERE fc.position = 1
  AND NOT EXISTS (SELECT 1 FROM fanfic_categories other WHERE other.fanfic_id = fc.fanfic_id AND other.position = 0);

CREATE INDEX idx_characters_without_category ON characters (owner_id, name) WHERE category_id IS NULL AND merged_into IS NULL;

-- +goose Down
DROP INDEX idx_characters_without_category;

DELETE FROM characters WHERE category_id IS NULL;
ALTER TABLE characters DROP CONSTRAINT characters_home_check;
ALTER TABLE characters ALTER COLUMN category_id SET NOT NULL;
