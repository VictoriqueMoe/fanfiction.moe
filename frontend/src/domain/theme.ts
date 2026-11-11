import type { SiteFont, ThemePreference } from "../types/app";

export const THEME_PREFERENCES: readonly ThemePreference[] = ["system", "light", "dark"];

export const THEME_LABELS: Readonly<Record<ThemePreference, string>> = {
    system: "Match my device",
    light: "Light",
    dark: "Dark",
};

export const FONT_SETTING = "font";

export const SITE_FONTS: readonly SiteFont[] = ["site", "system", "atkinson", "lexend", "opendyslexic", "literata"];

export const FONT_LABELS: Readonly<Record<SiteFont, string>> = {
    site: "Site style",
    system: "My device's font",
    atkinson: "Atkinson Hyperlegible",
    lexend: "Lexend",
    opendyslexic: "OpenDyslexic",
    literata: "Literata",
};

export function isThemePreference(value: string): value is ThemePreference {
    return THEME_PREFERENCES.some(preference => preference === value);
}

export function isSiteFont(value: unknown): value is SiteFont {
    return SITE_FONTS.some(font => font === value);
}
