import { type QueryClient, useMutation, useQueryClient } from "@tanstack/react-query";
import {
    addBannedGif,
    banUser,
    createInvite,
    deleteInvite,
    deleteUser,
    forceLogout,
    lockUser,
    removeBannedGif,
    removeUserRole,
    resetUserPassword,
    sendTestEmail,
    setUserDisplayName,
    setUserDisplayNameLock,
    setUserEmail,
    setUserRole,
    unbanUser,
    unlockUser,
    unverifyUserEmail,
    updateAdminSettings,
    uploadOGDefaultImage,
    updateRolePermissions,
    verifyUserEmail,
} from "../../api/endpoints/admin";
import { queryKeys } from "../../api/queryKeys";

function refreshAdmin(qc: QueryClient): Promise<void> {
    return qc.invalidateQueries({ queryKey: queryKeys.admin.all });
}

export function useBanUser() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: banUser, onSuccess: () => refreshAdmin(qc) });
}

export function useUnbanUser() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: unbanUser, onSuccess: () => refreshAdmin(qc) });
}

export function useLockUser() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: lockUser, onSuccess: () => refreshAdmin(qc) });
}

export function useUnlockUser() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: unlockUser, onSuccess: () => refreshAdmin(qc) });
}

export function useSetUserRole() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: setUserRole, onSuccess: () => refreshAdmin(qc) });
}

export function useRemoveUserRole() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: removeUserRole, onSuccess: () => refreshAdmin(qc) });
}

export function useDeleteUser() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: deleteUser,
        onSuccess: (_, id) => {
            qc.removeQueries({ queryKey: queryKeys.admin.user(id) });

            return refreshAdmin(qc);
        },
    });
}

export function useResetUserPassword() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: resetUserPassword, onSuccess: () => refreshAdmin(qc) });
}

export function useSetUserEmail() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: setUserEmail, onSuccess: () => refreshAdmin(qc) });
}

export function useVerifyUserEmail() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: verifyUserEmail, onSuccess: () => refreshAdmin(qc) });
}

export function useUnverifyUserEmail() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: unverifyUserEmail, onSuccess: () => refreshAdmin(qc) });
}

export function useSetUserDisplayName() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: setUserDisplayName, onSuccess: () => refreshAdmin(qc) });
}

export function useSetUserDisplayNameLock() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: setUserDisplayNameLock, onSuccess: () => refreshAdmin(qc) });
}

export function useForceLogout() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: forceLogout, onSuccess: () => refreshAdmin(qc) });
}

export function useUploadOGDefaultImage() {
    return useMutation({ mutationFn: uploadOGDefaultImage });
}

export function useUpdateAdminSettings() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: updateAdminSettings,
        onSuccess: async () => {
            await refreshAdmin(qc);
            await qc.invalidateQueries({ queryKey: queryKeys.auth.siteInfo() });
        },
    });
}

export function useSendTestEmail() {
    return useMutation({ mutationFn: sendTestEmail });
}

export function useCreateInvite() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: createInvite, onSuccess: () => refreshAdmin(qc) });
}

export function useDeleteInvite() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: deleteInvite, onSuccess: () => refreshAdmin(qc) });
}

export function useUpdateRolePermissions() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: updateRolePermissions, onSuccess: () => refreshAdmin(qc) });
}

export function useAddBannedGif() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: addBannedGif, onSuccess: () => refreshAdmin(qc) });
}

export function useRemoveBannedGif() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: removeBannedGif, onSuccess: () => refreshAdmin(qc) });
}
