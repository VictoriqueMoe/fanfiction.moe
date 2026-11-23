-- +goose Up
CREATE TABLE permissions (
    name TEXT PRIMARY KEY,
    label TEXT NOT NULL,
    restricted BOOLEAN NOT NULL DEFAULT FALSE,
    position SMALLINT NOT NULL UNIQUE
);

INSERT INTO permissions (name, label, restricted, position) VALUES
    ('view_admin_panel', 'View admin panel', FALSE, 1),
    ('view_audit_log', 'View audit log', FALSE, 2),
    ('manage_settings', 'Manage site settings', TRUE, 3),
    ('manage_roles', 'Manage roles and permissions', TRUE, 4),
    ('delete_any_user', 'Delete any user', FALSE, 5),
    ('ban_user', 'Ban and lock users', FALSE, 6),
    ('view_users', 'View user records', FALSE, 7),
    ('delete_any_comment', 'Delete any comment', FALSE, 8),
    ('edit_any_comment', 'Edit any comment', FALSE, 9),
    ('edit_any_fanfic', 'Edit any story', FALSE, 10),
    ('delete_any_fanfic', 'Delete any story', FALSE, 11),
    ('wrangle_categories', 'Review, rename and merge fandoms, characters and tags', FALSE, 12),
    ('manage_reports', 'Handle reports', FALSE, 13),
    ('reset_password', 'Reset user passwords', FALSE, 14),
    ('manage_user_account', 'Manage user accounts', FALSE, 15),
    ('manage_user_email', 'Manage user email addresses', FALSE, 16),
    ('set_email_verified', 'Set email verified', FALSE, 17);

DELETE FROM role_permissions rp WHERE NOT EXISTS (SELECT 1 FROM permissions p WHERE p.name = rp.permission);

ALTER TABLE role_permissions
    ADD CONSTRAINT role_permissions_permission_fkey FOREIGN KEY (permission) REFERENCES permissions (name) ON DELETE CASCADE;

-- +goose StatementBegin
CREATE FUNCTION granted_permissions(of_role TEXT) RETURNS TEXT[] AS $$
    SELECT COALESCE(array_agg(p.name ORDER BY p.name), '{}')
    FROM permissions p
    WHERE of_role IN ('super_admin', 'admin')
       OR (NOT p.restricted AND EXISTS (SELECT 1 FROM role_permissions rp WHERE rp.role = of_role AND rp.permission = p.name))
$$ LANGUAGE sql STABLE PARALLEL SAFE;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION granted_permissions(TEXT);

ALTER TABLE role_permissions DROP CONSTRAINT role_permissions_permission_fkey;

DROP TABLE permissions;
