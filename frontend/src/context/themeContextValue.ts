import { createContext } from "react";
import type { Look, ThemePreference } from "../types/app";

export type ThemeContextValue = {
    preference: ThemePreference;
    setPreference: (next: ThemePreference) => void;
    look: Look;
    setLook: (next: Look) => void;
};

export const ThemeContext = createContext<ThemeContextValue | null>(null);
