import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { listWranglingCategories, listWranglingCharacters } from "../../api/endpoints/wrangling";
import { queryKeys } from "../../api/queryKeys";
import type { PageQuery } from "../../types/api";

export function useWranglingCategories(query: PageQuery, enabled: boolean) {
    const q = useQuery({
        queryKey: queryKeys.wrangling.categories(query),
        queryFn: () => listWranglingCategories(query),
        placeholderData: keepPreviousData,
        enabled,
    });

    return { list: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useWranglingCharacters(query: PageQuery, enabled: boolean) {
    const q = useQuery({
        queryKey: queryKeys.wrangling.characters(query),
        queryFn: () => listWranglingCharacters(query),
        placeholderData: keepPreviousData,
        enabled,
    });

    return { list: q.data ?? null, loading: q.isLoading, error: q.error };
}
