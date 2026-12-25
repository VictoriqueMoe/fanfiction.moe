import type { DMsFrom } from "./chat";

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

export type ProfileTab = "stories" | "series" | "bookmarks" | "universes";

export type UserPrivateFields = {
    display_name_locked: boolean;
    email_verified: boolean;
    verify_grace_until?: string;
    email_notifications: boolean;
    default_profile_tab: ProfileTab;
    theme: string;
    dms_from: DMsFrom;
    hide_mature: boolean;
    allow_kudos: boolean;
    notification_popups: boolean;
    dob?: string;
    default_language: string;
    story_languages: string[];
    permissions: string[];
    settings: UserSettings;
};

export type UserSettings = {
    colour_scheme?: string;
    font?: string;
    text_size?: string;
    reader_typeface?: string;
    reader_size?: string;
    reader_measure?: string;
    reader_leading?: string;
    reader_layout?: string;
    editor_mode?: string;
    list_view?: string;
};

export type UserStats = {
    story_count: number;
    series_count: number;
    bookmark_count: number;
    universe_count: number;
    follower_count: number;
};

export type UserProfile = UserResponse & {
    bio: string;
    banner_url: string;
    banner_position: number;
    gender: string;
    pronoun_subject: string;
    pronoun_possessive: string;
    social_twitter: string;
    social_discord: string;
    social_tumblr: string;
    social_github: string;
    social_bluesky: string;
    social_fediverse: string;
    website: string;
    dms_from: DMsFrom;
    email?: string;
    email_public: boolean;
    dob?: string;
    dob_public?: boolean;
    stats: UserStats;
    private?: UserPrivateFields;
};

export type UpdateProfileRequest = {
    display_name: string;
    bio: string;
    banner_position: number;
    gender: string;
    pronoun_subject: string;
    pronoun_possessive: string;
    social_twitter: string;
    social_discord: string;
    social_tumblr: string;
    social_github: string;
    social_bluesky: string;
    social_fediverse: string;
    website: string;
    email_public: boolean;
    email_notifications: boolean;
    default_profile_tab: ProfileTab;
    dms_from: DMsFrom;
    hide_mature: boolean;
    dob: string;
    dob_public: boolean;
    allow_kudos: boolean;
    notification_popups: boolean;
    default_language: string;
    story_languages: string[];
};

export type ChangePasswordRequest = {
    old_password: string;
    new_password: string;
};

export type DeleteAccountRequest = {
    password: string;
};

export type BlockStatus = {
    blocking: boolean;
};
