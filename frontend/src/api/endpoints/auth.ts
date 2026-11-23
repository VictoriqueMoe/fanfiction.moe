import { apiFetch, apiPost } from "../client";
import type {
    ForgotPasswordRequest,
    LoginRequest,
    RegisterRequest,
    ResetPasswordRequest,
    SetEmailRequest,
    TwoFactorChallengeResponse,
    UserResponse,
    VerifyEmailRequest,
} from "../../types/api";
import type { SessionUser } from "../../types/app";

export async function register(body: RegisterRequest): Promise<UserResponse> {
    return apiPost<UserResponse, RegisterRequest>("/auth/register", body);
}

export async function login(body: LoginRequest): Promise<UserResponse | TwoFactorChallengeResponse> {
    return apiPost<UserResponse | TwoFactorChallengeResponse, LoginRequest>("/auth/login", body);
}

export async function logout(): Promise<void> {
    await apiPost<unknown, undefined>("/auth/logout", undefined);
}

export async function getSession(): Promise<SessionUser | null> {
    return apiFetch<SessionUser | null>("/auth/session");
}

export async function verifyEmail(body: VerifyEmailRequest): Promise<void> {
    await apiPost<unknown, VerifyEmailRequest>("/auth/verify-email", body);
}

export async function resendVerification(): Promise<void> {
    await apiPost<unknown, undefined>("/auth/resend-verification", undefined);
}

export async function forgotPassword(body: ForgotPasswordRequest): Promise<void> {
    await apiPost<unknown, ForgotPasswordRequest>("/auth/forgot-password", body);
}

export async function resetPassword(body: ResetPasswordRequest): Promise<void> {
    await apiPost<unknown, ResetPasswordRequest>("/auth/reset-password", body);
}

export async function setEmail(body: SetEmailRequest): Promise<void> {
    await apiPost<unknown, SetEmailRequest>("/auth/set-email", body);
}
