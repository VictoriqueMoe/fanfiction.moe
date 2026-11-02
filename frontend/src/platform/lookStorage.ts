import { isLook } from "../domain/look";
import type { Look } from "../types/app";
import { reportPlatformError } from "./errorReporter";

export const LOOK_STORAGE_KEY = "ffm-look";

export function readLook(): Look | null {
    let stored: string | null;

    try {
        stored = localStorage.getItem(LOOK_STORAGE_KEY);
    } catch (error) {
        reportPlatformError(error, "storage");
        return null;
    }

    if (stored === null || !isLook(stored)) {
        return null;
    }

    return stored;
}

export function writeLook(look: Look): void {
    try {
        localStorage.setItem(LOOK_STORAGE_KEY, look);
    } catch (error) {
        reportPlatformError(error, "storage");
    }
}
