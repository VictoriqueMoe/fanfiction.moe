-- name: ListRolePermissions :many
SELECT rp.role, rp.permission
FROM role_permissions rp
JOIN permissions p ON p.name = rp.permission
WHERE NOT p.restricted
ORDER BY rp.role, rp.permission;

-- name: ListPermissions :many
SELECT * FROM permissions ORDER BY position;

-- name: ListAssignablePermissions :many
SELECT * FROM permissions WHERE NOT restricted ORDER BY position;

-- name: DeleteRolePermissions :exec
DELETE FROM role_permissions WHERE role = $1;

-- name: InsertRolePermission :exec
INSERT INTO role_permissions (role, permission) VALUES ($1, $2) ON CONFLICT DO NOTHING;
