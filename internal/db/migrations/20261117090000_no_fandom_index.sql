-- +goose Up
CREATE INDEX idx_fanfics_no_fandom ON fanfics (updated_at DESC, id) WHERE catalogue_scopes = '{no-fandom}';

-- +goose Down
DROP INDEX idx_fanfics_no_fandom;
