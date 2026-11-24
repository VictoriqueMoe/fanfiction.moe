import { type QueryClient, useMutation, useQueryClient } from "@tanstack/react-query";
import {
    addSeriesStory,
    createSeries,
    deleteSeries,
    followPairing,
    giveKudos,
    removeBookmark,
    removeSeriesCover,
    removeSeriesStory,
    reorderSeries,
    saveBookmark,
    subscribe,
    takeBackKudos,
    unsubscribe,
    updateSeries,
    uploadSeriesCover,
} from "../../api/endpoints/shelf";
import { queryKeys } from "../../api/queryKeys";

async function refreshShelf(qc: QueryClient): Promise<void> {
    await Promise.all([
        qc.invalidateQueries({ queryKey: queryKeys.shelf.all }),
        qc.invalidateQueries({ queryKey: queryKeys.works.all }),
        qc.invalidateQueries({ queryKey: queryKeys.profile.all }),
    ]);
}

export function useGiveKudos() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: giveKudos, onSuccess: () => refreshShelf(qc) });
}

export function useTakeBackKudos() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: takeBackKudos, onSuccess: () => refreshShelf(qc) });
}

export function useSaveBookmark() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: saveBookmark, onSuccess: () => refreshShelf(qc) });
}

export function useRemoveBookmark() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: removeBookmark, onSuccess: () => refreshShelf(qc) });
}

export function useSubscribe() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: subscribe, onSuccess: () => refreshShelf(qc) });
}

export function useUnsubscribe() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: unsubscribe, onSuccess: () => refreshShelf(qc) });
}

export function useFollowPairing() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: followPairing, onSuccess: () => refreshShelf(qc) });
}

export function useCreateSeries() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: createSeries, onSuccess: () => refreshShelf(qc) });
}

export function useUpdateSeries() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: updateSeries, onSuccess: () => refreshShelf(qc) });
}

export function useUploadSeriesCover() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: uploadSeriesCover, onSuccess: () => refreshShelf(qc) });
}

export function useRemoveSeriesCover() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: removeSeriesCover, onSuccess: () => refreshShelf(qc) });
}

export function useDeleteSeries() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: deleteSeries, onSuccess: () => refreshShelf(qc) });
}

export function useAddSeriesStory() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: addSeriesStory, onSuccess: () => refreshShelf(qc) });
}

export function useRemoveSeriesStory() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: removeSeriesStory, onSuccess: () => refreshShelf(qc) });
}

export function useReorderSeries() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: reorderSeries, onSuccess: () => refreshShelf(qc) });
}
