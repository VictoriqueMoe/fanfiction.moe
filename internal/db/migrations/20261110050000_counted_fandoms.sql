-- +goose Up
ALTER TABLE category_totals
    ADD COLUMN public_category_count INTEGER NOT NULL DEFAULT 0 CHECK (public_category_count >= 0);

-- +goose Down
ALTER TABLE category_totals DROP COLUMN public_category_count;
