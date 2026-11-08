import { keepPreviousData, useQuery } from "@tanstack/react-query";
import {
    getSeries,
    listBookmarks,
    listCharacterPairings,
    listSubscriptions,
    listUserSeries,
    type ShelfTarget,
    subscriptionState,
} from "../../api/endpoints/shelf";
import { queryKeys } from "../../api/queryKeys";
import type { PageQuery, SubscriptionKind } from "../../types/api";

export function useBookmarks(username: string, query: PageQuery) {
    const q = useQuery({
        queryKey: queryKeys.shelf.bookmarks(username, query),
        queryFn: () => listBookmarks(username, query),
        enabled: username !== "",
        placeholderData: keepPreviousData,
    });

    return { bookmarks: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useSubscriptions(kind: SubscriptionKind, query: PageQuery) {
    const q = useQuery({
        queryKey: queryKeys.shelf.subscriptions(kind, query),
        queryFn: () => listSubscriptions(kind, query),
        placeholderData: keepPreviousData,
    });

    return { list: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useCharacterPairings(characterId: string, query: PageQuery, enabled: boolean) {
    const q = useQuery({
        queryKey: queryKeys.shelf.characterPairings(characterId, query),
        queryFn: () => listCharacterPairings(characterId, query),
        enabled: enabled && characterId !== "",
        placeholderData: keepPreviousData,
    });

    return { list: q.data ?? null, error: q.error };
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

export function useUserSeries(username: string, query: PageQuery) {
    const q = useQuery({
        queryKey: queryKeys.shelf.userSeries(username, query),
        queryFn: () => listUserSeries(username, query),
        enabled: username !== "",
        placeholderData: keepPreviousData,
    });

    return { list: q.data ?? null, loading: q.isLoading, error: q.error };
}
