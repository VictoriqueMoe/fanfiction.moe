import type { UserPrivateFields, UserResponse } from "./api";

export type ThemePreference = "system" | "light" | "dark";

export type SessionUser = UserResponse & {
    private: UserPrivateFields;
};
