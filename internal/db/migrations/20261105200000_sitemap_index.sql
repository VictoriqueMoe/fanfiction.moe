-- +goose Up
CREATE INDEX idx_fanfics_sitemap ON fanfics (created_at, id) WHERE status <> 'draft' AND visibility = 'public';
CREATE INDEX idx_categories_sitemap ON categories (created_at, id) WHERE merged_into IS NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_categories_sitemap;
DROP INDEX IF EXISTS idx_fanfics_sitemap;
