import { createContext } from "react";
import type { SiteFont, SiteTextSize, ThemePreference } from "../types/app";

export type ThemeContextValue = {
    preference: ThemePreference;
    setPreference: (next: ThemePreference) => void;
    font: SiteFont;
    setFont: (next: SiteFont) => void;
    textSize: SiteTextSize;
    setTextSize: (next: SiteTextSize) => void;
};

export const ThemeContext = createContext<ThemeContextValue | null>(null);
