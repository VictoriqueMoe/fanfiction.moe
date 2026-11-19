import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { queryKeys } from "../api/queryKeys";
import { setReaderLanguages } from "../api/readerLanguages";
import { reportClientError } from "../api/telemetry";
import { browserLanguage, storyLanguagesFrom } from "../domain/works";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";
import { useLanguages } from "./queries/works";
import { useAuth } from "./useAuth";

export type LanguageChoice = {
    defaultLanguage: string;
    storyLanguages: string[];
};

export type ReaderLanguages = LanguageChoice & {
    browser: string;
    ready: boolean;
    chooseOnDevice: (next: LanguageChoice) => void;
};

export function useReaderLanguages(): ReaderLanguages {
    const { user } = useAuth();
    const { languages, loading } = useLanguages();
    const qc = useQueryClient();
    const [device, setDevice] = useState<LanguageChoice>(() => ({
        defaultLanguage: LocalStorage.getString(STORAGE_KEYS.DEFAULT_LANGUAGE) ?? "",
        storyLanguages: storyLanguagesFrom(LocalStorage.getString(STORAGE_KEYS.STORY_LANGUAGES)),
    }));
    const browser = browserLanguage(languages, navigator.languages);
    const chosen =
        user === null
            ? device
            : { defaultLanguage: user.private.default_language, storyLanguages: user.private.story_languages };

    return {
        defaultLanguage: chosen.defaultLanguage === "" ? browser : chosen.defaultLanguage,
        storyLanguages: chosen.storyLanguages,
        browser,
        ready: !loading,
        chooseOnDevice: next => {
            setDevice(next);
            setReaderLanguages(next.storyLanguages);
            LocalStorage.setString(STORAGE_KEYS.DEFAULT_LANGUAGE, next.defaultLanguage);
            LocalStorage.setString(STORAGE_KEYS.STORY_LANGUAGES, next.storyLanguages.join(","));

            Promise.all([
                qc.invalidateQueries({ queryKey: queryKeys.works.all }),
                qc.invalidateQueries({ queryKey: queryKeys.shelf.all }),
                qc.invalidateQueries({ queryKey: queryKeys.search.all }),
                qc.invalidateQueries({ queryKey: queryKeys.universes.all }),
                qc.invalidateQueries({ queryKey: queryKeys.profile.all }),
            ]).catch((error: unknown) => {
                reportClientError(error, { source: "caught" });
            });
        },
    };
}
