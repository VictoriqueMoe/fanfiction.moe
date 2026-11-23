import { type QueryClient, useMutation, useQueryClient } from "@tanstack/react-query";
import {
    blockUser,
    changePassword,
    saveSettings,
    unblockUser,
    updateProfile,
    uploadAvatar,
    uploadBanner,
} from "../../api/endpoints/profile";
import { queryKeys } from "../../api/queryKeys";

async function refreshProfile(qc: QueryClient): Promise<void> {
    await Promise.all([
        qc.invalidateQueries({ queryKey: queryKeys.profile.all }),
        qc.invalidateQueries({ queryKey: queryKeys.auth.session() }),
    ]);
}

async function refreshAfterBlock(qc: QueryClient): Promise<void> {
    await Promise.all([
        qc.invalidateQueries({ queryKey: queryKeys.profile.all }),
        qc.invalidateQueries({ queryKey: queryKeys.works.all }),
        qc.invalidateQueries({ queryKey: queryKeys.shelf.all }),
        qc.invalidateQueries({ queryKey: queryKeys.universes.all }),
        qc.invalidateQueries({ queryKey: queryKeys.search.all }),
    ]);
}

export function useSaveSettings() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: saveSettings,
        onSuccess: () => qc.invalidateQueries({ queryKey: queryKeys.auth.session() }),
    });
}

export function useUpdateProfile() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: updateProfile,
        onSuccess: () =>
            Promise.all([
                refreshProfile(qc),
                qc.invalidateQueries({ queryKey: queryKeys.works.all }),
                qc.invalidateQueries({ queryKey: queryKeys.shelf.all }),
                qc.invalidateQueries({ queryKey: queryKeys.search.all }),
                qc.invalidateQueries({ queryKey: queryKeys.universes.all }),
            ]),
    });
}

export function useUploadAvatar() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: uploadAvatar, onSuccess: () => refreshProfile(qc) });
}

export function useUploadBanner() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: uploadBanner, onSuccess: () => refreshProfile(qc) });
}

export function useChangePassword() {
    return useMutation({ mutationFn: changePassword });
}

export function useBlockUser() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: blockUser, onSuccess: () => refreshAfterBlock(qc) });
}

export function useUnblockUser() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: unblockUser, onSuccess: () => refreshAfterBlock(qc) });
}
