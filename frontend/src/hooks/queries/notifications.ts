import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { listNotifications, unreadCount } from "../../api/endpoints/notifications";
import { queryKeys } from "../../api/queryKeys";
import type { NotificationShow } from "../../types/api";

export const NOTIFICATIONS_PAGE_SIZE = 20;

export function useNotifications(show: NotificationShow, offset: number, enabled: boolean) {
    const query = useQuery({
        queryKey: queryKeys.notifications.list(show, offset),
        queryFn: () => listNotifications(show, offset, NOTIFICATIONS_PAGE_SIZE),
        placeholderData: keepPreviousData,
        enabled,
    });

    return { list: query.data ?? null, loading: query.isLoading, error: query.error, refetch: query.refetch };
}

export function useUnreadCount(enabled: boolean) {
    const query = useQuery({
        queryKey: queryKeys.notifications.unread(),
        queryFn: () => unreadCount(),
        enabled,
        staleTime: Number.POSITIVE_INFINITY,
    });

    return { count: query.data?.count ?? 0, loading: query.isLoading };
}
