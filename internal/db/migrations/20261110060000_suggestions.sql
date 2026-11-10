-- +goose Up
CREATE TABLE suggestions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    author_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    body TEXT NOT NULL CHECK (btrim(body) <> ''),
    status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'done', 'archived')),
    resolved_by UUID REFERENCES users(id) ON DELETE SET NULL,
    resolved_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_suggestions_listing ON suggestions (created_at DESC, id DESC);
CREATE INDEX idx_suggestions_status_listing ON suggestions (status, created_at DESC, id DESC);
CREATE INDEX idx_suggestions_author_id ON suggestions (author_id);
CREATE INDEX idx_suggestions_resolved_by ON suggestions (resolved_by) WHERE resolved_by IS NOT NULL;

-- +goose Down
DROP TABLE suggestions;
