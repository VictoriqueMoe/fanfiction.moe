export type UserResponse = {
    id: string;
    username: string;
    display_name: string;
    avatar_url?: string;
    role?: string;
    created_at?: string;
    banned?: boolean;
    ban_reason?: string;
    locked?: boolean;
    lock_reason?: string;
};

export type UserPrivateFields = {
    display_name_locked: boolean;
    email_verified: boolean;
    verify_grace_until?: string;
    email_notifications: boolean;
    default_profile_tab: string;
    theme: string;
};
