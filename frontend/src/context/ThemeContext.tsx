import { type PropsWithChildren, useCallback, useLayoutEffect, useMemo, useState } from "react";
import { FONT_SETTING, isSiteFont, isThemePreference } from "../domain/theme";
import { useSaveSetting } from "../hooks/mutations/profile";
import { useAuth } from "../hooks/useAuth";
import { useSiteInfoState } from "../hooks/useSiteInfo";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";
import type { SiteFont, ThemePreference } from "../types/app";
import { ThemeContext } from "./themeContextValue";

export function ThemeProvider({ children }: PropsWithChildren) {
    const { siteInfo } = useSiteInfoState();
    const { user } = useAuth();
    const { mutate: saveSetting } = useSaveSetting();
    const [stored, setStored] = useState<ThemePreference | null>(() => {
        const saved = LocalStorage.getString(STORAGE_KEYS.THEME);

        return saved !== null && isThemePreference(saved) ? saved : null;
    });
    const [deviceFont, setDeviceFont] = useState<SiteFont | null>(() => {
        const saved = LocalStorage.getString(STORAGE_KEYS.FONT);

        return isSiteFont(saved) ? saved : null;
    });
    const [pickedFont, setPickedFont] = useState<SiteFont | null>(null);

    const siteDefault =
        siteInfo !== null && isThemePreference(siteInfo.default_theme) ? siteInfo.default_theme : "system";
    const preference = stored ?? siteDefault;

    const accountFont = user?.private.settings[FONT_SETTING];
    const font = pickedFont ?? (isSiteFont(accountFont) ? accountFont : (deviceFont ?? "site"));
    const signedIn = user !== null;

    useLayoutEffect(() => {
        if (preference === "system") {
            document.documentElement.removeAttribute("data-theme");
            return;
        }

        document.documentElement.setAttribute("data-theme", preference);
    }, [preference]);

    useLayoutEffect(() => {
        if (font === "site") {
            document.documentElement.removeAttribute("data-font");
            return;
        }

        document.documentElement.setAttribute("data-font", font);
    }, [font]);

    const setPreference = useCallback((next: ThemePreference) => {
        setStored(next);
        LocalStorage.setString(STORAGE_KEYS.THEME, next);
    }, []);

    const setFont = useCallback(
        (next: SiteFont) => {
            setPickedFont(next);
            setDeviceFont(next);
            LocalStorage.setString(STORAGE_KEYS.FONT, next);

            if (signedIn) {
                saveSetting({ key: FONT_SETTING, value: next });
            }
        },
        [signedIn, saveSetting],
    );

    const value = useMemo(
        () => ({ preference, setPreference, font, setFont }),
        [preference, setPreference, font, setFont],
    );

    return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}
