import { createContext } from "react";
import type { StaffPermission } from "../domain/permissions";
import type { SessionUser } from "../types/app";

export type AuthContextValue = {
    user: SessionUser | null;
    permissions: readonly StaffPermission[];
    loading: boolean;
    error: Error | null;
    retry: () => Promise<unknown>;
};

export const AuthContext = createContext<AuthContextValue | null>(null);
