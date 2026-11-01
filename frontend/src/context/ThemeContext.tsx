import { type PropsWithChildren, useCallback, useLayoutEffect, useMemo, useState } from "react";
import { isThemePreference } from "../domain/theme";
import { useSiteInfoState } from "../hooks/useSiteInfo";
import { readThemePreference, writeThemePreference } from "../platform/themeStorage";
import type { ThemePreference } from "../types/app";
import { ThemeContext } from "./themeContextValue";

export function ThemeProvider({ children }: PropsWithChildren) {
    const { siteInfo } = useSiteInfoState();
    const [stored, setStored] = useState<ThemePreference | null>(() => readThemePreference());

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
        writeThemePreference(next);
    }, []);

    const value = useMemo(() => ({ preference, setPreference }), [preference, setPreference]);

    return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}
