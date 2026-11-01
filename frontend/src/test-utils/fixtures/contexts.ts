import { vi } from "vitest";
import type { SiteInfoContextValue } from "../../context/siteInfoContextValue";
import type { ThemeContextValue } from "../../context/themeContextValue";
import type { SiteInfo } from "../../types/api";

export function makeSiteInfo(overrides: Partial<SiteInfo> = {}): SiteInfo {
    return {
        site_name: "fanfiction.moe",
        site_description: "",
        default_theme: "system",
        maintenance_mode: false,
        maintenance_title: "",
        maintenance_message: "",
        private_mode: false,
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
        ...overrides,
    };
}
