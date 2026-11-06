import { keepPreviousData, useQuery } from "@tanstack/react-query";
import {
    getSeries,
    listBookmarks,
    listSubscriptions,
    listUserSeries,
    type ShelfTarget,
    subscriptionState,
} from "../../api/endpoints/shelf";
import { queryKeys } from "../../api/queryKeys";

export const BOOKMARKS_PAGE_SIZE = 20;

export function useBookmarks(username: string, offset: number) {
    const q = useQuery({
        queryKey: queryKeys.shelf.bookmarks(username, offset),
        queryFn: () => listBookmarks(username, offset, BOOKMARKS_PAGE_SIZE),
        enabled: username !== "",
        placeholderData: keepPreviousData,
    });

    return { bookmarks: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useSubscriptions() {
    const q = useQuery({ queryKey: queryKeys.shelf.subscriptions(), queryFn: listSubscriptions });

    return { subscriptions: q.data?.subscriptions ?? [], loading: q.isLoading, error: q.error };
}

export function useSubscriptionState(target: ShelfTarget, enabled: boolean) {
    const q = useQuery({
        queryKey: queryKeys.shelf.subscription(target.kind, target.id),
        queryFn: () => subscriptionState(target),
        enabled,
    });

    return { subscribed: q.data?.subscribed ?? false };
}

export function useSeries(id: string) {
    const q = useQuery({ queryKey: queryKeys.shelf.series(id), queryFn: () => getSeries(id), retry: false });

    return { series: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useUserSeries(username: string) {
    const q = useQuery({
        queryKey: queryKeys.shelf.userSeries(username),
        queryFn: () => listUserSeries(username),
        enabled: username !== "",
    });

    return { series: q.data?.series ?? [], loading: q.isLoading, error: q.error };
}
