export const AUDIT_ACTION_LABELS: Readonly<Record<string, string>> = {
    user_created: "Account created",
    password_reset: "Password reset by email",
    set_role: "Role given",
    remove_role: "Role removed",
    ban_user: "Banned",
    unban_user: "Unbanned",
    lock_user: "Locked",
    unlock_user: "Unlocked",
    delete_user: "Account deleted by staff",
    reset_password: "Password reset by staff",
    set_user_email: "Email changed by staff",
    verify_user_email: "Email marked verified",
    unverify_user_email: "Email marked unverified",
    set_display_name: "Display name changed by staff",
    lock_display_name: "Display name locked",
    unlock_display_name: "Display name unlocked",
    force_logout: "Logged out everywhere by staff",
    update_settings: "Settings changed",
    send_test_email: "Test email sent",
    create_invite: "Invite created",
    delete_invite: "Invite deleted",
    update_role_permissions: "Role permissions changed",
    two_factor_enabled: "Two-factor turned on",
    two_factor_disabled: "Two-factor turned off",
    change_password: "Password changed",
    change_email: "Email changed",
    delete_account: "Account deleted by its owner",
    login_banned: "Banned account tried to log in",
};

export function auditActionLabel(action: string): string {
    return AUDIT_ACTION_LABELS[action] ?? action.replaceAll("_", " ");
}
