import type { UserPrivateFields, UserResponse } from "./api";

export type ThemePreference = "system" | "light" | "dark" | "sepia" | "contrast";

export type SessionUser = UserResponse & {
    private: UserPrivateFields;
};
