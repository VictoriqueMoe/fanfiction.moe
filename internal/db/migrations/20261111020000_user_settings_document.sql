-- +goose Up
CREATE TABLE user_settings_document (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    settings JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO user_settings_document (user_id, settings, updated_at)
SELECT user_id, jsonb_object_agg(key, value), MAX(updated_at)
FROM user_settings
GROUP BY user_id;

DROP TABLE user_settings;

ALTER TABLE user_settings_document RENAME TO user_settings;
ALTER TABLE user_settings RENAME CONSTRAINT user_settings_document_pkey TO user_settings_pkey;
ALTER TABLE user_settings RENAME CONSTRAINT user_settings_document_user_id_fkey TO user_settings_user_id_fkey;

-- +goose Down
CREATE TABLE user_settings_rows (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key TEXT NOT NULL,
    value JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (user_id, key)
);

INSERT INTO user_settings_rows (user_id, key, value, updated_at)
SELECT document.user_id, entry.key, entry.value, document.updated_at
FROM user_settings document, jsonb_each(document.settings) entry;

DROP TABLE user_settings;

ALTER TABLE user_settings_rows RENAME TO user_settings;
ALTER TABLE user_settings RENAME CONSTRAINT user_settings_rows_pkey TO user_settings_pkey;
ALTER TABLE user_settings RENAME CONSTRAINT user_settings_rows_user_id_fkey TO user_settings_user_id_fkey;
