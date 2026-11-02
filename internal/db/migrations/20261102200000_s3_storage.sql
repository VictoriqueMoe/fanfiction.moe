-- +goose Up
ALTER TYPE storage_backend ADD VALUE 's3';

ALTER TABLE stored_files ADD COLUMN fallback BOOLEAN NOT NULL DEFAULT false;

CREATE INDEX idx_stored_files_backend ON stored_files(backend);
CREATE INDEX idx_stored_files_fallback ON stored_files(key) WHERE fallback;

-- +goose Down
DROP INDEX IF EXISTS idx_stored_files_fallback;
DROP INDEX IF EXISTS idx_stored_files_backend;

ALTER TABLE stored_files DROP COLUMN IF EXISTS fallback;

ALTER TYPE storage_backend RENAME TO storage_backend_old;
CREATE TYPE storage_backend AS ENUM ('local');
ALTER TABLE stored_files ALTER COLUMN backend TYPE storage_backend USING backend::text::storage_backend;
DROP TYPE storage_backend_old;
