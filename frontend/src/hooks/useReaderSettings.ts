import { useState } from "react";
import {
    parseReaderSettings,
    type ReaderSettings,
    toAccountReaderSettings,
    withAccountReaderSettings,
} from "../domain/readerSettings";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";
import { useSaveSettings } from "./mutations/profile";
import { useAuth } from "./useAuth";

export type ReaderSettingsState = {
    settings: ReaderSettings;
    update: (change: Partial<ReaderSettings>) => void;
};

export function useReaderSettings(): ReaderSettingsState {
    const { user } = useAuth();
    const { mutate: saveSettings } = useSaveSettings();
    const [device, setDevice] = useState<ReaderSettings>(() =>
        parseReaderSettings(LocalStorage.getString(STORAGE_KEYS.READER_SETTINGS)),
    );
    const [picked, setPicked] = useState<Partial<ReaderSettings>>({});

    const saved = user === null ? device : withAccountReaderSettings(device, user.private.settings);
    const settings = { ...saved, ...picked };

    return {
        settings,
        update: change => {
            const next = { ...settings, ...change };
            setPicked({ ...picked, ...change });
            setDevice(next);
            LocalStorage.setJSON(STORAGE_KEYS.READER_SETTINGS, next);

            if (user !== null) {
                saveSettings(toAccountReaderSettings(change));
            }
        },
    };
}
