import { keepPreviousData, useQuery } from "@tanstack/react-query";
import {
    getAdminSettings,
    getAdminUser,
    getAdminUserAuditLog,
    getAuditLog,
    getPermissionSettings,
    listAdminUsers,
    listBannedGifs,
    listInvites,
} from "../../api/endpoints/admin";
import { queryKeys } from "../../api/queryKeys";

export const ADMIN_USERS_PAGE_SIZE = 20;

export const AUDIT_LOG_PAGE_SIZE = 50;

export const INVITES_PAGE_SIZE = 50;

export function useAdminUsers(search: string, offset: number) {
    const query = useQuery({
        queryKey: queryKeys.admin.users(search, offset),
        queryFn: () => listAdminUsers(search, offset, ADMIN_USERS_PAGE_SIZE),
        placeholderData: keepPreviousData,
    });

    return { users: query.data ?? null, loading: query.isLoading, error: query.error, refetch: query.refetch };
}

export function useAdminUser(id: string) {
    const query = useQuery({
        queryKey: queryKeys.admin.user(id),
        queryFn: () => getAdminUser(id),
    });

    return { user: query.data ?? null, loading: query.isLoading, error: query.error, refetch: query.refetch };
}

export function useAdminUserAuditLog(id: string, offset: number) {
    const query = useQuery({
        queryKey: queryKeys.admin.userAuditLog(id, offset),
        queryFn: () => getAdminUserAuditLog(id, offset, AUDIT_LOG_PAGE_SIZE),
    });

    return { log: query.data ?? null, loading: query.isLoading, error: query.error, refetch: query.refetch };
}

export function useAuditLog(action: string, offset: number) {
    const query = useQuery({
        queryKey: queryKeys.admin.auditLog(action, offset),
        queryFn: () => getAuditLog(action, offset, AUDIT_LOG_PAGE_SIZE),
        placeholderData: keepPreviousData,
    });

    return { log: query.data ?? null, loading: query.isLoading, error: query.error, refetch: query.refetch };
}

export function useAdminSettings() {
    const query = useQuery({
        queryKey: queryKeys.admin.settings(),
        queryFn: () => getAdminSettings(),
    });

    return { settings: query.data ?? null, loading: query.isLoading, error: query.error, refetch: query.refetch };
}

export function useInvites(offset: number) {
    const query = useQuery({
        queryKey: queryKeys.admin.invites(offset),
        queryFn: () => listInvites(offset, INVITES_PAGE_SIZE),
    });

    return { invites: query.data ?? null, loading: query.isLoading, error: query.error, refetch: query.refetch };
}

export function usePermissionSettings() {
    const query = useQuery({
        queryKey: queryKeys.admin.permissions(),
        queryFn: () => getPermissionSettings(),
    });

    return { permissions: query.data ?? null, loading: query.isLoading, error: query.error, refetch: query.refetch };
}

export function useBannedGifs() {
    const query = useQuery({
        queryKey: queryKeys.admin.bannedGifs(),
        queryFn: listBannedGifs,
    });

    return { bans: query.data?.entries ?? [], loading: query.isLoading, error: query.error };
}
