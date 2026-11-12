import type { UserPrivateFields, UserResponse } from "./api";

export type ThemePreference = "system" | "light" | "dark";

export type SiteFont = "site" | "system" | "atkinson" | "lexend" | "opendyslexic" | "literata";

export type SiteTextSize = "small" | "medium" | "large" | "huge";

export type SessionUser = UserResponse & {
    private: UserPrivateFields;
};
