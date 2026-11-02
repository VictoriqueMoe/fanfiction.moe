import type { UserPrivateFields, UserResponse } from "./user";

export type LoginRequest = {
    username: string;
    password: string;
    remember: boolean;
    turnstile_token?: string;
};

export type RegisterRequest = LoginRequest & {
    email: string;
    display_name: string;
    invite_code?: string;
};

export type ForgotPasswordRequest = {
    username: string;
    turnstile_token?: string;
};

export type ResetPasswordRequest = {
    token: string;
    new_password: string;
};

export type VerifyEmailRequest = {
    token: string;
};

export type SetEmailRequest = {
    email: string;
    password: string;
};

export type SessionResponse = {
    authenticated: boolean;
    user?: UserResponse;
    private?: UserPrivateFields;
    permissions?: string[];
};
