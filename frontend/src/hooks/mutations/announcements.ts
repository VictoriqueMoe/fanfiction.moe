import { type QueryClient, useMutation, useQueryClient } from "@tanstack/react-query";
import {
    createAnnouncement,
    deleteAnnouncement,
    pinAnnouncement,
    updateAnnouncement,
} from "../../api/endpoints/announcements";
import { queryKeys } from "../../api/queryKeys";

async function refreshAnnouncements(qc: QueryClient): Promise<void> {
    await Promise.all([
        qc.invalidateQueries({ queryKey: queryKeys.announcements.all }),
        qc.invalidateQueries({ queryKey: queryKeys.search.all }),
    ]);
}

export function useCreateAnnouncement() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: createAnnouncement, onSuccess: () => refreshAnnouncements(qc) });
}

export function useUpdateAnnouncement() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: updateAnnouncement, onSuccess: () => refreshAnnouncements(qc) });
}

export function usePinAnnouncement() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: pinAnnouncement, onSuccess: () => refreshAnnouncements(qc) });
}

export function useDeleteAnnouncement() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: deleteAnnouncement, onSuccess: () => refreshAnnouncements(qc) });
}
