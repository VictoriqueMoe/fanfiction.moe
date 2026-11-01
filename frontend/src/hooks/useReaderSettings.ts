import { useState } from "react";
import type { ReaderSettings } from "../domain/readerSettings";
import { readReaderSettings, writeReaderSettings } from "../platform/readerSettingsStorage";

export type ReaderSettingsState = {
    settings: ReaderSettings;
    update: (change: Partial<ReaderSettings>) => void;
};

export function useReaderSettings(): ReaderSettingsState {
    const [settings, setSettings] = useState<ReaderSettings>(() => readReaderSettings());

    return {
        settings,
        update: change => {
            const next = { ...settings, ...change };
            setSettings(next);
            writeReaderSettings(next);
        },
    };
}
