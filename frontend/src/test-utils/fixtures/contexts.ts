import { vi } from "vitest";
import type { AuthContextValue } from "../../context/authContextValue";
import type { SiteInfoContextValue } from "../../context/siteInfoContextValue";
import type { ThemeContextValue } from "../../context/themeContextValue";
import type { SiteInfo } from "../../types/api";
import type { SessionUser } from "../../types/app";

export function makeSiteInfo(overrides: Partial<SiteInfo> = {}): SiteInfo {
    return {
        site_name: "fanfiction.moe",
        site_description: "",
        registration_type: "open",
        default_theme: "system",
        maintenance_mode: false,
        maintenance_title: "",
        maintenance_message: "",
        announcement_banner: "",
        turnstile_enabled: false,
        turnstile_site_key: "",
        email_enabled: true,
        max_attachments: 4,
        max_image_size: 10485760,
        app_latest_version: "",
        app_minimum_version: "",
        app_download_url: "",
        version: "test",
        ...overrides,
    };
}

export function makeSiteInfoContext(overrides: Partial<SiteInfoContextValue> = {}): SiteInfoContextValue {
    return {
        siteInfo: makeSiteInfo(),
        loading: false,
        error: null,
        retry: () => Promise.resolve(),
        ...overrides,
    };
}

export function makeThemeContext(overrides: Partial<ThemeContextValue> = {}): ThemeContextValue {
    return {
        preference: "system",
        setPreference: vi.fn(),
        font: "site",
        setFont: vi.fn(),
        textSize: "medium",
        setTextSize: vi.fn(),
        ...overrides,
    };
}

export function makeSessionUser(overrides: Partial<SessionUser> = {}): SessionUser {
    return {
        id: "0b6c7f1e-6f3a-4d2b-9c1e-3a5b7d9f1a3c",
        username: "victorique",
        display_name: "Victorique",
        private: {
            display_name_locked: false,
            email_verified: true,
            email_notifications: true,
            default_profile_tab: "stories",
            theme: "",
            dms_from: "everyone",
            hide_mature: false,
            default_language: "",
            story_languages: [],
            permissions: [],
            allow_kudos: true,
            notification_popups: true,
            settings: {},
        },
        ...overrides,
    };
}

export function makeAuthContext(overrides: Partial<AuthContextValue> = {}): AuthContextValue {
    return {
        user: null,
        permissions: [],
        loading: false,
        error: null,
        retry: () => Promise.resolve(),
        ...overrides,
    };
}
