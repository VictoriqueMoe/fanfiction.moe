import { type PropsWithChildren, useCallback, useLayoutEffect, useMemo, useState } from "react";
import { isThemePreference } from "../domain/theme";
import { useSiteInfoState } from "../hooks/useSiteInfo";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";
import type { ThemePreference } from "../types/app";
import { ThemeContext } from "./themeContextValue";

export function ThemeProvider({ children }: PropsWithChildren) {
    const { siteInfo } = useSiteInfoState();
    const [stored, setStored] = useState<ThemePreference | null>(() => {
        const saved = LocalStorage.getString(STORAGE_KEYS.THEME);

        return saved !== null && isThemePreference(saved) ? saved : null;
    });

    const siteDefault =
        siteInfo !== null && isThemePreference(siteInfo.default_theme) ? siteInfo.default_theme : "system";
    const preference = stored ?? siteDefault;

    useLayoutEffect(() => {
        if (preference === "system") {
            document.documentElement.removeAttribute("data-theme");
            return;
        }

        document.documentElement.setAttribute("data-theme", preference);
    }, [preference]);

    const setPreference = useCallback((next: ThemePreference) => {
        setStored(next);
        LocalStorage.setString(STORAGE_KEYS.THEME, next);
    }, []);

    const value = useMemo(() => ({ preference, setPreference }), [preference, setPreference]);

    return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}
