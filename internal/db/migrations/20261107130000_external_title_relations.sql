-- +goose Up
CREATE TABLE external_title_relations (
    kind TEXT NOT NULL,
    external_id TEXT NOT NULL,
    related_kind TEXT NOT NULL,
    related_external_id TEXT NOT NULL,
    PRIMARY KEY (kind, external_id, related_kind, related_external_id),
    FOREIGN KEY (kind, external_id) REFERENCES external_titles(kind, external_id) ON DELETE CASCADE,
    FOREIGN KEY (related_kind, related_external_id) REFERENCES external_titles(kind, external_id) ON DELETE CASCADE
);

CREATE INDEX idx_external_title_relations_related ON external_title_relations (related_kind, related_external_id);

UPDATE external_titles
SET queued_at = NOW(), linked = FALSE
WHERE fetched_at IS NOT NULL AND category_id IS NOT NULL;

-- +goose Down
DROP TABLE external_title_relations;
