import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { getBlockStatus, getProfile, listStaff, listUserUniverses } from "../../api/endpoints/profile";
import { queryKeys } from "../../api/queryKeys";

export const PROFILE_UNIVERSES_PAGE_SIZE = 40;

export function useProfile(username: string) {
    const q = useQuery({
        queryKey: queryKeys.profile.byUsername(username),
        queryFn: () => getProfile(username),
        enabled: username !== "",
    });

    return { profile: q.data ?? null, loading: q.isLoading, error: q.error };
}

export function useUserUniverses(username: string, offset: number) {
    const q = useQuery({
        queryKey: queryKeys.profile.universes(username, offset),
        queryFn: () => listUserUniverses(username, offset, PROFILE_UNIVERSES_PAGE_SIZE),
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
