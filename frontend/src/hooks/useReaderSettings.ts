import { useState } from "react";
import { parseReaderSettings, type ReaderSettings } from "../domain/readerSettings";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";

export type ReaderSettingsState = {
    settings: ReaderSettings;
    update: (change: Partial<ReaderSettings>) => void;
};

export function useReaderSettings(): ReaderSettingsState {
    const [settings, setSettings] = useState<ReaderSettings>(() =>
        parseReaderSettings(LocalStorage.getString(STORAGE_KEYS.READER_SETTINGS)),
    );

    return {
        settings,
        update: change => {
            const next = { ...settings, ...change };
            setSettings(next);
            LocalStorage.setJSON(STORAGE_KEYS.READER_SETTINGS, next);
        },
    };
}
