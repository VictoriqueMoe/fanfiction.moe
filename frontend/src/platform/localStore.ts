import { reportPlatformError } from "./errorReporter";

export const STORAGE_KEYS = {
    THEME: "ffm-theme",
    FONT: "ffm-font",
    TEXT_SIZE: "ffm-text-size",
    READER_SETTINGS: "ffm-reader-settings",
    STORY_DRAFT: "ffm-story-draft",
    ADULT_CONSENT: "ffm-adult-consent",
    PAGE_SIZE: "ffm-page-size",
    ANNOUNCEMENT_SEEN: "ffm-announcement-seen",
    INSTALL_DISMISSED: "ffm-install-dismissed",
    TABLE_SORT: (list: string) => `ffm-table-sort:${list}`,
    TABLE_VIEW: (list: string) => `ffm-table-view:${list}`,
    SLIP_COLLAPSED: (list: string) => `ffm-slip-collapsed:${list}`,
} as const;

function browserStore(area: () => Storage) {
    const getString = (key: string): string | null => {
        try {
            return area().getItem(key);
        } catch (error) {
            reportPlatformError(error, "storage");

            return null;
        }
    };

    const setString = (key: string, value: string): boolean => {
        try {
            area().setItem(key, value);

            return true;
        } catch (error) {
            reportPlatformError(error, "storage");

            return false;
        }
    };

    return {
        getString,
        setString,
        getJSON: <T>(key: string): T | null => {
            const value = getString(key);
            if (value === null) {
                return null;
            }

            try {
                return JSON.parse(value) as T;
            } catch {
                return null;
            }
        },
        setJSON: <T>(key: string, value: T): boolean => setString(key, JSON.stringify(value)),
        remove: (key: string): void => {
            try {
                area().removeItem(key);
            } catch (error) {
                reportPlatformError(error, "storage");
            }
        },
        clear: (): void => {
            area().clear();
        },
    };
}

export const LocalStorage = browserStore(() => localStorage);

export const SessionStorage = browserStore(() => sessionStorage);
