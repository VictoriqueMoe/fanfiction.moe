import type {
    BlockStatus,
    ChangePasswordRequest,
    DeleteAccountRequest,
    PageQuery,
    SaveSettingRequest,
    UniverseList,
    UpdateProfileRequest,
    UserProfile,
    UserResponse,
} from "../../types/api";
import { apiDelete, apiDeleteWithBody, apiFetch, apiPost, apiPostFormData, apiPut, buildQueryString } from "../client";

export function listStaff(): Promise<UserResponse[]> {
    return apiFetch<UserResponse[]>("/staff");
}

export function getProfile(username: string): Promise<UserProfile> {
    return apiFetch<UserProfile>(`/users/${encodeURIComponent(username)}`);
}

export function listUserUniverses(username: string, query: PageQuery): Promise<UniverseList> {
    return apiFetch<UniverseList>(`/users/${encodeURIComponent(username)}/universes${buildQueryString(query)}`);
}

export function updateProfile(body: UpdateProfileRequest): Promise<void> {
    return apiPut<void, UpdateProfileRequest>("/auth/profile", body);
}

export function saveSetting(setting: SaveSettingRequest): Promise<void> {
    return apiPut<void, Pick<SaveSettingRequest, "value">>(`/auth/settings/${encodeURIComponent(setting.key)}`, {
        value: setting.value,
    });
}

export function uploadAvatar(file: File): Promise<{ avatar_url: string }> {
    const form = new FormData();
    form.append("avatar", file);

    return apiPostFormData<{ avatar_url: string }>("/auth/avatar", form);
}

export function uploadBanner(file: File): Promise<{ banner_url: string }> {
    const form = new FormData();
    form.append("banner", file);

    return apiPostFormData<{ banner_url: string }>("/auth/banner", form);
}

export function changePassword(body: ChangePasswordRequest): Promise<void> {
    return apiPut<void, ChangePasswordRequest>("/auth/password", body);
}

export function deleteAccount(body: DeleteAccountRequest): Promise<void> {
    return apiDeleteWithBody<void, DeleteAccountRequest>("/auth/account", body);
}

export function getBlockStatus(userId: string): Promise<BlockStatus> {
    return apiFetch<BlockStatus>(`/users/${encodeURIComponent(userId)}/block-status`);
}

export function blockUser(userId: string): Promise<void> {
    return apiPost<void, undefined>(`/users/${encodeURIComponent(userId)}/block`, undefined);
}

export function unblockUser(userId: string): Promise<void> {
    return apiDelete<void>(`/users/${encodeURIComponent(userId)}/block`);
}
