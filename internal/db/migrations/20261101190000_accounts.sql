-- +goose Up

CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    display_name TEXT NOT NULL,
    display_name_locked BOOLEAN NOT NULL DEFAULT FALSE,
    bio TEXT NOT NULL DEFAULT '',
    avatar_url TEXT NOT NULL DEFAULT '',
    banner_url TEXT NOT NULL DEFAULT '',
    banner_position REAL NOT NULL DEFAULT 50.0 CHECK (banner_position >= 0 AND banner_position <= 100),
    pronoun_subject TEXT NOT NULL DEFAULT 'they',
    pronoun_possessive TEXT NOT NULL DEFAULT 'their',
    website TEXT NOT NULL DEFAULT '',
    social_twitter TEXT NOT NULL DEFAULT '',
    social_bluesky TEXT NOT NULL DEFAULT '',
    social_tumblr TEXT NOT NULL DEFAULT '',
    social_discord TEXT NOT NULL DEFAULT '',
    social_github TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    email_public BOOLEAN NOT NULL DEFAULT FALSE,
    email_notifications BOOLEAN NOT NULL DEFAULT FALSE,
    email_verified BOOLEAN NOT NULL DEFAULT FALSE,
    verify_grace_until TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    theme TEXT NOT NULL DEFAULT '',
    default_profile_tab TEXT NOT NULL DEFAULT 'stories'
        CHECK (default_profile_tab IN ('stories', 'series', 'bookmarks', 'universes')),
    banned_at TIMESTAMPTZ,
    banned_by UUID REFERENCES users(id) ON DELETE SET NULL,
    ban_reason TEXT NOT NULL DEFAULT '',
    locked_at TIMESTAMPTZ,
    locked_by UUID REFERENCES users(id) ON DELETE SET NULL,
    lock_reason TEXT NOT NULL DEFAULT '',
    approved_at TIMESTAMPTZ,
    approved_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    search_vector tsvector GENERATED ALWAYS AS (
        setweight(to_tsvector('simple', coalesce(display_name, '')), 'A') ||
        setweight(to_tsvector('simple', coalesce(username, '')), 'A') ||
        setweight(to_tsvector('english', coalesce(bio, '')), 'B')
    ) STORED
);

CREATE UNIQUE INDEX idx_users_email_unique ON users (LOWER(email)) WHERE email <> '';
CREATE INDEX idx_users_locked_at ON users (locked_at);
CREATE INDEX idx_users_banned_by ON users (banned_by) WHERE banned_by IS NOT NULL;
CREATE INDEX idx_users_locked_by ON users (locked_by) WHERE locked_by IS NOT NULL;
CREATE INDEX idx_users_approved_by ON users (approved_by) WHERE approved_by IS NOT NULL;
CREATE INDEX idx_users_search_vector ON users USING GIN (search_vector);
CREATE INDEX idx_users_display_name_trgm ON users USING GIN (display_name gin_trgm_ops);
CREATE INDEX idx_users_username_trgm ON users USING GIN (username gin_trgm_ops);

CREATE TABLE user_roles (
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role TEXT NOT NULL CHECK (role IN ('super_admin', 'admin', 'moderator', 'wrangler')),
    PRIMARY KEY (user_id, role)
);

CREATE TABLE role_permissions (
    role TEXT NOT NULL,
    permission TEXT NOT NULL,
    PRIMARY KEY (role, permission),
    CONSTRAINT role_permissions_editable_role_only CHECK (role IN ('moderator', 'wrangler'))
);

INSERT INTO role_permissions (role, permission) VALUES
    ('moderator', 'view_admin_panel'),
    ('moderator', 'view_users'),
    ('moderator', 'delete_any_comment'),
    ('moderator', 'edit_any_comment'),
    ('moderator', 'ban_user'),
    ('moderator', 'manage_user_account'),
    ('moderator', 'edit_any_fanfic'),
    ('moderator', 'delete_any_fanfic'),
    ('moderator', 'manage_reports'),
    ('wrangler', 'view_admin_panel'),
    ('wrangler', 'wrangle_categories');

CREATE TABLE sessions (
    token TEXT PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_sessions_user_id ON sessions (user_id);
CREATE INDEX idx_sessions_expires_at ON sessions (expires_at);

CREATE TABLE invites (
    code TEXT PRIMARY KEY,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    used_by UUID REFERENCES users(id) ON DELETE SET NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_invites_created_by ON invites (created_by);
CREATE INDEX idx_invites_used_by ON invites (used_by) WHERE used_by IS NOT NULL;

CREATE TABLE password_reset_tokens (
    token_hash TEXT PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_password_reset_tokens_user_id ON password_reset_tokens (user_id);
CREATE INDEX idx_password_reset_tokens_expires_at ON password_reset_tokens (expires_at);

CREATE TABLE email_verification_tokens (
    token_hash TEXT PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_email_verification_tokens_user_id ON email_verification_tokens (user_id);
CREATE INDEX idx_email_verification_tokens_expires_at ON email_verification_tokens (expires_at);

CREATE TABLE audit_log (
    id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
    actor_id UUID REFERENCES users(id) ON DELETE SET NULL,
    subject_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id TEXT,
    details TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_log_actor ON audit_log (actor_id);
CREATE INDEX idx_audit_log_action ON audit_log (action);
CREATE INDEX idx_audit_log_created_at ON audit_log (created_at DESC);
CREATE INDEX idx_audit_log_subject ON audit_log (subject_id, created_at DESC) WHERE subject_id IS NOT NULL;

ALTER TABLE site_settings
    ADD CONSTRAINT site_settings_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES users(id) ON DELETE SET NULL;

-- +goose Down

ALTER TABLE site_settings DROP CONSTRAINT site_settings_updated_by_fkey;

DROP TABLE audit_log;
DROP TABLE email_verification_tokens;
DROP TABLE password_reset_tokens;
DROP TABLE invites;
DROP TABLE sessions;
DROP TABLE role_permissions;
DROP TABLE user_roles;
DROP TABLE users;
