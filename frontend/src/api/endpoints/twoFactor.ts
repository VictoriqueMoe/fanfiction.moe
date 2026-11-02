import { apiDeleteWithBody, apiFetch, apiPost } from "../client";
import type {
    TwoFactorCodeRequest,
    TwoFactorEnrolmentRequest,
    TwoFactorEnrolmentResponse,
    TwoFactorRecoveryCodesResponse,
    TwoFactorStatusResponse,
    TwoFactorVerifyRequest,
    UserResponse,
} from "../../types/api";

export async function getTwoFactorStatus(): Promise<TwoFactorStatusResponse> {
    return apiFetch<TwoFactorStatusResponse>("/auth/two-factor");
}

export async function beginTwoFactorEnrolment(body: TwoFactorEnrolmentRequest): Promise<TwoFactorEnrolmentResponse> {
    return apiPost<TwoFactorEnrolmentResponse, TwoFactorEnrolmentRequest>("/auth/two-factor/enrolment", body);
}

export async function confirmTwoFactorEnrolment(body: TwoFactorCodeRequest): Promise<TwoFactorRecoveryCodesResponse> {
    return apiPost<TwoFactorRecoveryCodesResponse, TwoFactorCodeRequest>("/auth/two-factor/confirmation", body);
}

export async function disableTwoFactor(body: TwoFactorCodeRequest): Promise<void> {
    await apiDeleteWithBody<unknown, TwoFactorCodeRequest>("/auth/two-factor", body);
}

export async function verifyTwoFactor(body: TwoFactorVerifyRequest): Promise<UserResponse> {
    return apiPost<UserResponse, TwoFactorVerifyRequest>("/auth/two-factor/verify", body);
}
