import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { listNotifications, unreadCount } from "../../api/endpoints/notifications";
import { queryKeys } from "../../api/queryKeys";
import type { NotificationShow, PageQuery } from "../../types/api";

export function useNotifications(show: NotificationShow, page: PageQuery, enabled: boolean) {
    const query = useQuery({
        queryKey: queryKeys.notifications.list(show, page),
        queryFn: () => listNotifications(show, page),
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
