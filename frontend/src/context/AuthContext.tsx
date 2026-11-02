import { type PropsWithChildren, useEffect, useMemo } from "react";
import { setUserSessionHeld } from "../api/sessionLost";
import { staffPermissions } from "../domain/permissions";
import { useSession } from "../hooks/queries/auth";
import type { SessionUser } from "../types/app";
import { AuthContext, type AuthContextValue } from "./authContextValue";

export function AuthProvider({ children }: PropsWithChildren) {
    const { session, loading, error, refetch } = useSession();
    const sessionUser = session?.authenticated ? session.user : undefined;
    const sessionPrivate = session?.authenticated ? session.private : undefined;
    const granted = session?.permissions;

    const user = useMemo<SessionUser | null>(() => {
        if (sessionUser === undefined || sessionPrivate === undefined) {
            return null;
        }

        return { ...sessionUser, private: sessionPrivate };
    }, [sessionUser, sessionPrivate]);

    const userSessionHeld = user !== null;

    useEffect(() => {
        setUserSessionHeld(userSessionHeld);
    }, [userSessionHeld]);

    const permissions = useMemo(() => (user === null ? [] : staffPermissions(granted ?? [])), [user, granted]);

    const value = useMemo<AuthContextValue>(
        () => ({ user, permissions, loading, error, retry: refetch }),
        [user, permissions, loading, error, refetch],
    );

    return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}
