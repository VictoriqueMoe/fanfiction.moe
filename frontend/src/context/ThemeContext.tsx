import { type PropsWithChildren, useCallback, useLayoutEffect, useMemo, useState } from "react";
import { DEFAULT_LOOK } from "../domain/look";
import { isThemePreference } from "../domain/theme";
import { useSiteInfoState } from "../hooks/useSiteInfo";
import { readLook, writeLook } from "../platform/lookStorage";
import { readThemePreference, writeThemePreference } from "../platform/themeStorage";
import type { Look, ThemePreference } from "../types/app";
import { ThemeContext } from "./themeContextValue";

export function ThemeProvider({ children }: PropsWithChildren) {
    const { siteInfo } = useSiteInfoState();
    const [stored, setStored] = useState<ThemePreference | null>(() => readThemePreference());
    const [look, setLookState] = useState<Look>(() => readLook() ?? DEFAULT_LOOK);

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

    useLayoutEffect(() => {
        document.documentElement.setAttribute("data-look", look);
    }, [look]);

    const setPreference = useCallback((next: ThemePreference) => {
        setStored(next);
        writeThemePreference(next);
    }, []);

    const setLook = useCallback((next: Look) => {
        setLookState(next);
        writeLook(next);
    }, []);

    const value = useMemo(
        () => ({ preference, setPreference, look, setLook }),
        [preference, setPreference, look, setLook],
    );

    return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}
