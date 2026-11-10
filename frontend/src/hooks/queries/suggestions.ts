import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { getSuggestion, listSuggestions } from "../../api/endpoints/suggestions";
import { queryKeys } from "../../api/queryKeys";
import type { PageQuery, SuggestionFilter } from "../../types/api";

export function useSuggestions(status: SuggestionFilter, query: PageQuery) {
    const q = useQuery({
        queryKey: queryKeys.suggestions.list(status, query),
        queryFn: () => listSuggestions(status, query),
        placeholderData: keepPreviousData,
    });

    return { suggestions: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useSuggestion(id: string) {
    const q = useQuery({
        queryKey: queryKeys.suggestions.detail(id),
        queryFn: () => getSuggestion(id),
        enabled: id !== "",
        retry: false,
    });

    return { suggestion: q.data ?? null, loading: q.isLoading, error: q.error };
}
