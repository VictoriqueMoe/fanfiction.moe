import { matchQuery, type QueryClient, useMutation, useQueryClient } from "@tanstack/react-query";
import {
    forgotPassword,
    login,
    logout,
    register,
    resendVerification,
    resetPassword,
    setEmail,
    verifyEmail,
} from "../../api/endpoints/auth";
import { deleteAccount } from "../../api/endpoints/profile";
import { queryKeys } from "../../api/queryKeys";
import { clearSessionLost } from "../../api/sessionLost";
import { isTwoFactorChallenge } from "../../domain/twoFactor";
import type { SessionResponse } from "../../types/api";

const SIGNED_OUT: SessionResponse = { authenticated: false };

function forgetAccountData(qc: QueryClient): void {
    const kept = [queryKeys.auth.siteInfo(), queryKeys.auth.session()];

    qc.removeQueries({ predicate: query => !kept.some(queryKey => matchQuery({ queryKey }, query)) });
}

export async function signedIn(qc: QueryClient): Promise<void> {
    clearSessionLost();
    forgetAccountData(qc);

    await qc.invalidateQueries({ queryKey: queryKeys.auth.session() });
}

function signedOut(qc: QueryClient): void {
    qc.setQueryData(queryKeys.auth.session(), SIGNED_OUT);
    forgetAccountData(qc);
}

export function useRegister() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: register,
        onSuccess: () => signedIn(qc),
    });
}

export function useLogin() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: login,
        onSuccess: async response => {
            if (isTwoFactorChallenge(response)) {
                return;
            }

            await signedIn(qc);
        },
    });
}

export function useLogout() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: logout,
        onSuccess: () => {
            signedOut(qc);
        },
    });
}

export function useVerifyEmail() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: verifyEmail,
        onSuccess: () => qc.invalidateQueries({ queryKey: queryKeys.auth.session() }),
    });
}

export function useResendVerification() {
    return useMutation({ mutationFn: resendVerification });
}

export function useForgotPassword() {
    return useMutation({ mutationFn: forgotPassword });
}

export function useResetPassword() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: resetPassword,
        onSuccess: () => {
            signedOut(qc);
        },
    });
}

export function useDeleteAccount(onDeleted: () => void) {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: deleteAccount,
        onSuccess: () => {
            onDeleted();
            signedOut(qc);
        },
    });
}

export function useSetEmail() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: setEmail,
        onSuccess: () => qc.invalidateQueries({ queryKey: queryKeys.auth.session() }),
    });
}
