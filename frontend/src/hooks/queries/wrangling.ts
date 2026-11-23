import { keepPreviousData, useQuery } from "@tanstack/react-query";
import {
    listStoryCharacters,
    listWranglingCategories,
    listWranglingCharacters,
    listWranglingStories,
} from "../../api/endpoints/wrangling";
import { queryKeys } from "../../api/queryKeys";
import type { PageQuery, StorySelection } from "../../types/api";

export function useWranglingStories(categoryId: string, query: PageQuery, author: string) {
    const q = useQuery({
        queryKey: queryKeys.wrangling.stories(categoryId, query, author),
        queryFn: () => listWranglingStories(categoryId, query, author),
        placeholderData: keepPreviousData,
    });

    return { list: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useStoryCharacters(categoryId: string, selection: StorySelection | null, targetId: string) {
    const enabled = selection !== null && targetId !== "";
    const q = useQuery({
        queryKey: queryKeys.wrangling.storyCharacters(categoryId, selection, targetId),
        queryFn: () =>
            listStoryCharacters(
                categoryId,
                selection ?? { fanfic_ids: [], everything: false, author: "", search: "" },
                targetId,
            ),
        enabled,
    });

    return { list: enabled ? (q.data ?? null) : null, loading: q.isLoading, error: q.error };
}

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
