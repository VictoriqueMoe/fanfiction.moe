import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { quickSearch, searchSite } from "../../api/endpoints/search";
import { queryKeys } from "../../api/queryKeys";
import { useDebouncedValue } from "../useDebouncedValue";

const MIN_QUERY_LENGTH = 2;
export const SEARCH_DEBOUNCE_MS = 200;

export function useQuickSearch(query: string, types: string, perType: number) {
    const trimmed = useDebouncedValue(query.trim(), SEARCH_DEBOUNCE_MS);
    const q = useQuery({
        queryKey: queryKeys.search.quick(trimmed, types),
        queryFn: () => quickSearch(trimmed, types, perType),
        enabled: trimmed.length >= MIN_QUERY_LENGTH,
        staleTime: 30_000,
    });

    return {
        results: trimmed.length >= MIN_QUERY_LENGTH ? (q.data?.results ?? []) : [],
        loading: q.isLoading || q.isFetching,
    };
}

export function useSiteSearch(query: string, types: string, parents: string, limit: number, offset: number) {
    const trimmed = useDebouncedValue(query.trim(), SEARCH_DEBOUNCE_MS);
    const q = useQuery({
        queryKey: queryKeys.search.full(trimmed, types, parents, limit, offset),
        queryFn: () => searchSite(trimmed, types, parents, limit, offset),
        enabled: trimmed.length >= MIN_QUERY_LENGTH,
        placeholderData: keepPreviousData,
        staleTime: 15_000,
    });

    return {
        results: trimmed.length >= MIN_QUERY_LENGTH ? (q.data?.results ?? []) : [],
        total: q.data?.total ?? 0,
        loading: q.isLoading,
        fetching: q.isFetching,
    };
}
