import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { getAnnouncement, getLatestAnnouncement, listAnnouncements } from "../../api/endpoints/announcements";
import { queryKeys } from "../../api/queryKeys";
import type { PageQuery } from "../../types/api";

export function useAnnouncements(query: PageQuery) {
    const q = useQuery({
        queryKey: queryKeys.announcements.list(query),
        queryFn: () => listAnnouncements(query),
        placeholderData: keepPreviousData,
    });

    return { announcements: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useLatestAnnouncement() {
    const q = useQuery({
        queryKey: queryKeys.announcements.latest(),
        queryFn: getLatestAnnouncement,
    });

    return { announcement: q.data?.announcement ?? null, loading: q.isLoading, error: q.error };
}

export function useAnnouncement(id: string) {
    const q = useQuery({
        queryKey: queryKeys.announcements.detail(id),
        queryFn: () => getAnnouncement(id),
        enabled: id !== "",
        retry: false,
    });

    return { announcement: q.data ?? null, loading: q.isLoading, error: q.error };
}
