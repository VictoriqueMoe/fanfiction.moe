import { type PropsWithChildren, useCallback, useLayoutEffect, useMemo, useState } from "react";
import { isSiteFont, isSiteTextSize, isThemePreference } from "../domain/theme";
import { useSaveSettings } from "../hooks/mutations/profile";
import { useAuth } from "../hooks/useAuth";
import { useSiteInfoState } from "../hooks/useSiteInfo";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";
import type { SiteFont, SiteTextSize, ThemePreference } from "../types/app";
import { ThemeContext } from "./themeContextValue";

export function ThemeProvider({ children }: PropsWithChildren) {
    const { siteInfo } = useSiteInfoState();
    const { user } = useAuth();
    const { mutate: saveSettings } = useSaveSettings();
    const [stored, setStored] = useState<ThemePreference | null>(() => {
        const saved = LocalStorage.getString(STORAGE_KEYS.THEME);

        return isThemePreference(saved) ? saved : null;
    });
    const [pickedPreference, setPickedPreference] = useState<ThemePreference | null>(null);
    const [deviceFont, setDeviceFont] = useState<SiteFont | null>(() => {
        const saved = LocalStorage.getString(STORAGE_KEYS.FONT);

        return isSiteFont(saved) ? saved : null;
    });
    const [pickedFont, setPickedFont] = useState<SiteFont | null>(null);
    const [deviceTextSize, setDeviceTextSize] = useState<SiteTextSize | null>(() => {
        const saved = LocalStorage.getString(STORAGE_KEYS.TEXT_SIZE);

        return isSiteTextSize(saved) ? saved : null;
    });
    const [pickedTextSize, setPickedTextSize] = useState<SiteTextSize | null>(null);

    const siteDefault =
        siteInfo !== null && isThemePreference(siteInfo.default_theme) ? siteInfo.default_theme : "system";
    const accountPreference = user?.private.settings.colour_scheme;
    const preference =
        pickedPreference ?? (isThemePreference(accountPreference) ? accountPreference : (stored ?? siteDefault));

    const accountFont = user?.private.settings.font;
    const font = pickedFont ?? (isSiteFont(accountFont) ? accountFont : (deviceFont ?? "site"));
    const accountTextSize = user?.private.settings.text_size;
    const textSize =
        pickedTextSize ?? (isSiteTextSize(accountTextSize) ? accountTextSize : (deviceTextSize ?? "medium"));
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

    useLayoutEffect(() => {
        if (textSize === "medium") {
            document.documentElement.removeAttribute("data-text-size");
            return;
        }

        document.documentElement.setAttribute("data-text-size", textSize);
    }, [textSize]);

    const setPreference = useCallback(
        (next: ThemePreference) => {
            setPickedPreference(next);
            setStored(next);
            LocalStorage.setString(STORAGE_KEYS.THEME, next);

            if (signedIn) {
                saveSettings({ colour_scheme: next });
            }
        },
        [signedIn, saveSettings],
    );

    const setFont = useCallback(
        (next: SiteFont) => {
            setPickedFont(next);
            setDeviceFont(next);
            LocalStorage.setString(STORAGE_KEYS.FONT, next);

            if (signedIn) {
                saveSettings({ font: next });
            }
        },
        [signedIn, saveSettings],
    );

    const setTextSize = useCallback(
        (next: SiteTextSize) => {
            setPickedTextSize(next);
            setDeviceTextSize(next);
            LocalStorage.setString(STORAGE_KEYS.TEXT_SIZE, next);

            if (signedIn) {
                saveSettings({ text_size: next });
            }
        },
        [signedIn, saveSettings],
    );

    const value = useMemo(
        () => ({ preference, setPreference, font, setFont, textSize, setTextSize }),
        [preference, setPreference, font, setFont, textSize, setTextSize],
    );

    return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}
