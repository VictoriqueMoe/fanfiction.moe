export const ROLE_LABELS: Readonly<Record<string, string>> = {
    super_admin: "Super admin",
    admin: "Admin",
    moderator: "Moderator",
    wrangler: "Wrangler",
};

export const GRANTABLE_ROLES: readonly string[] = ["moderator", "wrangler", "admin"];

const SITE_STAFF: readonly string[] = ["super_admin", "admin", "moderator"];

export function isSiteStaff(role: string | undefined): boolean {
    return role !== undefined && SITE_STAFF.includes(role);
}

export function roleLabel(role: string | undefined): string {
    if (role === undefined || role === "") {
        return "Member";
    }

    return ROLE_LABELS[role] ?? role;
}
