import type { SiteFont, SiteTextSize, ThemePreference } from "../types/app";

export const THEME_PREFERENCES: readonly ThemePreference[] = ["system", "light", "dark"];

export const THEME_LABELS: Readonly<Record<ThemePreference, string>> = {
    system: "Match my device",
    light: "Light",
    dark: "Dark",
};

export const SITE_FONTS: readonly SiteFont[] = ["site", "system", "atkinson", "lexend", "opendyslexic", "literata"];

export const FONT_LABELS: Readonly<Record<SiteFont, string>> = {
    site: "Site style",
    system: "My device's font",
    atkinson: "Atkinson Hyperlegible",
    lexend: "Lexend",
    opendyslexic: "OpenDyslexic",
    literata: "Literata",
};

export const SITE_TEXT_SIZES: readonly SiteTextSize[] = ["small", "medium", "large", "huge"];

export const TEXT_SIZE_LABELS: Readonly<Record<SiteTextSize, string>> = {
    small: "Small",
    medium: "Medium",
    large: "Large",
    huge: "Huge",
};

export function isThemePreference(value: unknown): value is ThemePreference {
    return THEME_PREFERENCES.some(preference => preference === value);
}

export function isSiteFont(value: unknown): value is SiteFont {
    return SITE_FONTS.some(font => font === value);
}

export function isSiteTextSize(value: unknown): value is SiteTextSize {
    return SITE_TEXT_SIZES.some(size => size === value);
}
