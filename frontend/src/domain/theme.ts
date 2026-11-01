import type { ThemePreference } from "../types/app";

export const THEME_PREFERENCES: readonly ThemePreference[] = ["system", "light", "dark", "sepia", "contrast"];

export const THEME_LABELS: Readonly<Record<ThemePreference, string>> = {
    system: "Match my device",
    light: "Light",
    dark: "Dark",
    sepia: "Sepia",
    contrast: "High contrast",
};

export function isThemePreference(value: string): value is ThemePreference {
    return THEME_PREFERENCES.some(preference => preference === value);
}
