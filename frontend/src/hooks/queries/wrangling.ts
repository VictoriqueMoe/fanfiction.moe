import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { listWranglingCategories, listWranglingCharacters } from "../../api/endpoints/wrangling";
import { queryKeys } from "../../api/queryKeys";

export const WRANGLING_PAGE_SIZE = 20;

export function useWranglingCategories(offset: number, enabled: boolean) {
    const q = useQuery({
        queryKey: queryKeys.wrangling.categories(offset),
        queryFn: () => listWranglingCategories(offset, WRANGLING_PAGE_SIZE),
        placeholderData: keepPreviousData,
        enabled,
    });

    return { list: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useWranglingCharacters(offset: number, enabled: boolean) {
    const q = useQuery({
        queryKey: queryKeys.wrangling.characters(offset),
        queryFn: () => listWranglingCharacters(offset, WRANGLING_PAGE_SIZE),
        placeholderData: keepPreviousData,
        enabled,
    });

    return { list: q.data ?? null, loading: q.isLoading, error: q.error };
}
