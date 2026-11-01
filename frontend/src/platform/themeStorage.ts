import { isThemePreference } from "../domain/theme";
import type { ThemePreference } from "../types/app";
import { reportPlatformError } from "./errorReporter";

export const THEME_STORAGE_KEY = "ffm-theme";

export function readThemePreference(): ThemePreference | null {
    let stored: string | null;

    try {
        stored = localStorage.getItem(THEME_STORAGE_KEY);
    } catch (error) {
        reportPlatformError(error, "storage");
        return null;
    }

    if (stored === null || !isThemePreference(stored)) {
        return null;
    }

    return stored;
}

export function writeThemePreference(preference: ThemePreference): void {
    try {
        localStorage.setItem(THEME_STORAGE_KEY, preference);
    } catch (error) {
        reportPlatformError(error, "storage");
    }
}
