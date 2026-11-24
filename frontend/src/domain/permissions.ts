import type { SessionUser } from "../types/app";

export type StaffPermission =
    | "view_admin_panel"
    | "view_audit_log"
    | "manage_settings"
    | "manage_roles"
    | "delete_any_user"
    | "ban_user"
    | "view_users"
    | "delete_any_comment"
    | "edit_any_comment"
    | "edit_any_fanfic"
    | "delete_any_fanfic"
    | "wrangle_categories"
    | "manage_reports"
    | "reset_password"
    | "manage_user_account"
    | "manage_user_email"
    | "set_email_verified"
    | "edit_any_character"
    | "delete_any_character";

export const STAFF_PERMISSIONS: readonly StaffPermission[] = [
    "view_admin_panel",
    "view_audit_log",
    "manage_settings",
    "manage_roles",
    "delete_any_user",
    "ban_user",
    "view_users",
    "delete_any_comment",
    "edit_any_comment",
    "edit_any_fanfic",
    "delete_any_fanfic",
    "wrangle_categories",
    "manage_reports",
    "reset_password",
    "manage_user_account",
    "manage_user_email",
    "set_email_verified",
    "edit_any_character",
    "delete_any_character",
];

export function permissionsOf(user: SessionUser): StaffPermission[] {
    return STAFF_PERMISSIONS.filter(permission => user.private.permissions.includes(permission));
}
