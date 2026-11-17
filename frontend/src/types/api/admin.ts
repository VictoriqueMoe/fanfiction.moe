import type { UserResponse } from "./user";

export type AdminUserItem = {
    id: string;
    username: string;
    display_name: string;
    avatar_url: string;
    role?: string;
    banned: boolean;
    locked: boolean;
    created_at: string;
};

export type AdminUserListResponse = {
    users: AdminUserItem[];
    total: number;
    total_capped: boolean;
    limit: number;
    offset: number;
};

export type AdminUserDetailResponse = AdminUserItem & {
    email?: string;
    email_verified: boolean;
    display_name_locked: boolean;
    ban_reason?: string;
    banned_at?: string;
    banned_by?: UserResponse;
    lock_reason?: string;
    locked_at?: string;
};

export type AuditLogEntry = {
    id: number;
    actor_id: string;
    actor_name: string;
    actor_username?: string;
    action: string;
    target_type: string;
    target_id: string;
    details: string;
    created_at: string;
    subject_id?: string;
    subject_name?: string;
    subject_username?: string;
};

export type AuditLogListResponse = {
    entries: AuditLogEntry[];
    total: number;
    limit: number;
    offset: number;
};

export type SettingsResponse = {
    settings: Record<string, string>;
};

export type InviteResponse = {
    code: string;
    created_by: string;
    used_by?: string;
    used_at?: string;
    created_at: string;
};

export type InviteListResponse = {
    invites: InviteResponse[];
    total: number;
    limit: number;
    offset: number;
};

export type PermissionCatalogueItem = {
    permission: string;
    label: string;
};

export type RolePermissionsItem = {
    role: string;
    label: string;
    permissions: string[];
};

export type PermissionSettingsResponse = {
    permissions: PermissionCatalogueItem[];
    roles: RolePermissionsItem[];
};

export type AdminResetPasswordResponse = {
    password: string;
};
