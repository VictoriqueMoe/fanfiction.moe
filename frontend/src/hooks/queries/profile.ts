import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { getBlockStatus, getProfile, listStaff, listUserUniverses } from "../../api/endpoints/profile";
import { queryKeys } from "../../api/queryKeys";
import type { PageQuery } from "../../types/api";

export function useProfile(username: string) {
    const q = useQuery({
        queryKey: queryKeys.profile.byUsername(username),
        queryFn: () => getProfile(username),
        enabled: username !== "",
    });

    return { profile: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useUserUniverses(username: string, query: PageQuery) {
    const q = useQuery({
        queryKey: queryKeys.profile.universes(username, query),
        queryFn: () => listUserUniverses(username, query),
        enabled: username !== "",
        placeholderData: keepPreviousData,
    });

    return { universes: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useStaff() {
    const q = useQuery({ queryKey: queryKeys.profile.staff(), queryFn: listStaff });

    return { staff: q.data ?? [], loading: q.isLoading, error: q.error };
}

export function useBlockStatus(userId: string, enabled: boolean) {
    const q = useQuery({
        queryKey: queryKeys.profile.block(userId),
        queryFn: () => getBlockStatus(userId),
        enabled: enabled && userId !== "",
    });

    return { status: q.data ?? null, loading: q.isLoading, error: q.error };
}
