import { apiDelete, apiDeleteWithBody, apiFetch, apiPost, apiPostFormData, apiPut, buildQueryString } from "../client";
import type {
    AdminResetPasswordResponse,
    AdminUserDetailResponse,
    AdminUserListResponse,
    AuditLogListResponse,
    BannedGif,
    BannedGifCreate,
    BannedGifList,
    InviteListResponse,
    InviteResponse,
    PageQuery,
    PermissionSettingsResponse,
    SettingsResponse,
} from "../../types/api";

export type AdminUserReason = {
    id: string;
    reason: string;
};

export type AdminUserRole = {
    id: string;
    role: string;
};

export type AdminUserEmail = {
    id: string;
    email: string;
};

export type AdminUserDisplayName = {
    id: string;
    displayName: string;
};

export type AdminUserDisplayNameLock = {
    id: string;
    locked: boolean;
};

export type AdminRolePermissions = {
    role: string;
    permissions: string[];
};

function userPath(id: string, action = ""): string {
    return `/admin/users/${encodeURIComponent(id)}${action}`;
}

export async function listAdminUsers(query: PageQuery): Promise<AdminUserListResponse> {
    return apiFetch<AdminUserListResponse>(`/admin/users${buildQueryString(query)}`);
}

export async function getAdminUser(id: string): Promise<AdminUserDetailResponse> {
    return apiFetch<AdminUserDetailResponse>(userPath(id));
}

export async function getAdminUserAuditLog(id: string, offset: number, limit: number): Promise<AuditLogListResponse> {
    return apiFetch<AuditLogListResponse>(`${userPath(id, "/audit-log")}${buildQueryString({ offset, limit })}`);
}

export async function banUser({ id, reason }: AdminUserReason): Promise<void> {
    await apiPost<unknown, { reason: string }>(userPath(id, "/ban"), { reason });
}

export async function unbanUser(id: string): Promise<void> {
    await apiPost<unknown, undefined>(userPath(id, "/unban"), undefined);
}

export async function lockUser({ id, reason }: AdminUserReason): Promise<void> {
    await apiPost<unknown, { reason: string }>(userPath(id, "/lock"), { reason });
}

export async function unlockUser(id: string): Promise<void> {
    await apiPost<unknown, undefined>(userPath(id, "/unlock"), undefined);
}

export async function setUserRole({ id, role }: AdminUserRole): Promise<void> {
    await apiPost<unknown, { role: string }>(userPath(id, "/role"), { role });
}

export async function removeUserRole({ id, role }: AdminUserRole): Promise<void> {
    await apiDeleteWithBody<unknown, { role: string }>(userPath(id, "/role"), { role });
}

export async function deleteUser(id: string): Promise<void> {
    await apiDelete<unknown>(userPath(id));
}

export async function resetUserPassword(id: string): Promise<AdminResetPasswordResponse> {
    return apiPost<AdminResetPasswordResponse, undefined>(userPath(id, "/reset-password"), undefined);
}

export async function setUserEmail({ id, email }: AdminUserEmail): Promise<void> {
    await apiPut<unknown, { email: string }>(userPath(id, "/email"), { email });
}

export async function verifyUserEmail(id: string): Promise<void> {
    await apiPost<unknown, undefined>(userPath(id, "/verify-email"), undefined);
}

export async function unverifyUserEmail(id: string): Promise<void> {
    await apiPost<unknown, undefined>(userPath(id, "/unverify-email"), undefined);
}

export async function setUserDisplayName({ id, displayName }: AdminUserDisplayName): Promise<void> {
    await apiPut<unknown, { display_name: string }>(userPath(id, "/display-name"), { display_name: displayName });
}

export async function setUserDisplayNameLock({ id, locked }: AdminUserDisplayNameLock): Promise<void> {
    await apiPut<unknown, { locked: boolean }>(userPath(id, "/display-name-lock"), { locked });
}

export async function forceLogout(id: string): Promise<void> {
    await apiPost<unknown, undefined>(userPath(id, "/force-logout"), undefined);
}

export async function getAuditLog(action: string, query: PageQuery): Promise<AuditLogListResponse> {
    return apiFetch<AuditLogListResponse>(
        `/admin/audit-log${buildQueryString({ action, offset: query.offset, limit: query.limit })}`,
    );
}

export async function getAdminSettings(): Promise<SettingsResponse> {
    return apiFetch<SettingsResponse>("/admin/settings");
}

export async function uploadOGDefaultImage(file: File): Promise<{ image_url: string }> {
    const form = new FormData();
    form.append("image", file);

    return apiPostFormData<{ image_url: string }>("/admin/settings/og-image", form);
}

export async function updateAdminSettings(settings: Record<string, string>): Promise<void> {
    await apiPut<unknown, { settings: Record<string, string> }>("/admin/settings", { settings });
}

export async function sendTestEmail(): Promise<void> {
    await apiPost<unknown, undefined>("/admin/settings/test-email", undefined);
}

export async function listInvites(offset: number, limit: number): Promise<InviteListResponse> {
    return apiFetch<InviteListResponse>(`/admin/invites${buildQueryString({ offset, limit })}`);
}

export async function createInvite(): Promise<InviteResponse> {
    return apiPost<InviteResponse, undefined>("/admin/invites", undefined);
}

export async function deleteInvite(code: string): Promise<void> {
    await apiDelete<unknown>(`/admin/invites/${encodeURIComponent(code)}`);
}

export async function getPermissionSettings(): Promise<PermissionSettingsResponse> {
    return apiFetch<PermissionSettingsResponse>("/admin/permissions");
}

export async function updateRolePermissions({ role, permissions }: AdminRolePermissions): Promise<void> {
    await apiPut<unknown, { permissions: string[] }>(`/admin/permissions/roles/${encodeURIComponent(role)}`, {
        permissions,
    });
}

export async function listBannedGifs(): Promise<BannedGifList> {
    return apiFetch<BannedGifList>("/admin/banned-gifs");
}

export async function addBannedGif(create: BannedGifCreate): Promise<void> {
    await apiPost<unknown, BannedGifCreate>("/admin/banned-gifs", create);
}

export async function removeBannedGif(ban: Pick<BannedGif, "kind" | "value">): Promise<void> {
    await apiDelete<unknown>(`/admin/banned-gifs/${ban.kind}/${encodeURIComponent(ban.value)}`);
}
