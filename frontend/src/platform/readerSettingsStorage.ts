import { parseReaderSettings, type ReaderSettings } from "../domain/readerSettings";
import { reportPlatformError } from "./errorReporter";

export const READER_SETTINGS_STORAGE_KEY = "ffm-reader-settings";

export function readReaderSettings(): ReaderSettings {
    let stored: string | null;

    try {
        stored = localStorage.getItem(READER_SETTINGS_STORAGE_KEY);
    } catch (error) {
        reportPlatformError(error, "storage");
        stored = null;
    }

    return parseReaderSettings(stored);
}

export function writeReaderSettings(settings: ReaderSettings): void {
    try {
        localStorage.setItem(READER_SETTINGS_STORAGE_KEY, JSON.stringify(settings));
    } catch (error) {
        reportPlatformError(error, "storage");
    }
}
