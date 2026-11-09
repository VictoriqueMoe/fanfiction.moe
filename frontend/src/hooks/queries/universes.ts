import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { getCharacterProfile, getLorePage, listLore, listUniverses } from "../../api/endpoints/universes";
import { queryKeys } from "../../api/queryKeys";
import type { PageQuery } from "../../types/api";

export function useUniverses(query: PageQuery) {
    const q = useQuery({
        queryKey: queryKeys.universes.list(query),
        queryFn: () => listUniverses(query),
        placeholderData: keepPreviousData,
    });

    return { universes: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useLore(universeId: string) {
    const q = useQuery({
        queryKey: queryKeys.universes.lore(universeId),
        queryFn: () => listLore(universeId),
        enabled: universeId !== "",
    });

    return { pages: q.data?.pages ?? [], loading: q.isLoading, error: q.error };
}

export function useLorePage(pageId: string) {
    const q = useQuery({
        queryKey: queryKeys.universes.lorePage(pageId),
        queryFn: () => getLorePage(pageId),
        enabled: pageId !== "",
        retry: false,
    });

    return { page: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useCharacterProfile(characterId: string) {
    const q = useQuery({
        queryKey: queryKeys.universes.character(characterId),
        queryFn: () => getCharacterProfile(characterId),
        enabled: characterId !== "",
        retry: false,
    });

    return { character: q.data ?? null, loading: q.isLoading, error: q.error };
}
