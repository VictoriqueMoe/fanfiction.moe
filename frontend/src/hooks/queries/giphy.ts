import { useQuery } from "@tanstack/react-query";
import { getLinkPreview, listGifFavourites, searchGifs, trendingGifs } from "../../api/endpoints/giphy";
import { queryKeys } from "../../api/queryKeys";
import { useDebouncedValue } from "../useDebouncedValue";

const GIF_DEBOUNCE_MS = 300;

export function useGifs(query: string, enabled: boolean) {
    const trimmed = useDebouncedValue(query.trim(), GIF_DEBOUNCE_MS);
    const q = useQuery({
        queryKey: queryKeys.giphy.search(trimmed),
        queryFn: () => (trimmed === "" ? trendingGifs(0) : searchGifs(trimmed, 0)),
        enabled,
        staleTime: 5 * 60_000,
        retry: false,
    });

    return { gifs: q.data?.data ?? [], loading: q.isLoading, error: q.error };
}

export function useGifFavourites(enabled: boolean) {
    const q = useQuery({
        queryKey: queryKeys.giphy.favourites(),
        queryFn: listGifFavourites,
        enabled,
    });

    return { favourites: q.data?.data ?? [], loading: q.isLoading, error: q.error };
}

export function useLinkPreview(url: string) {
    const q = useQuery({
        queryKey: queryKeys.giphy.linkPreview(url),
        queryFn: () => getLinkPreview(url),
        staleTime: 60 * 60_000,
        retry: false,
    });

    return { preview: q.data ?? null };
}
