import { type PropsWithChildren, useEffect, useMemo } from "react";
import { setUserSessionHeld } from "../api/sessionLost";
import { permissionsOf } from "../domain/permissions";
import { useSession } from "../hooks/queries/auth";
import { AuthContext, type AuthContextValue } from "./authContextValue";

export function AuthProvider({ children }: PropsWithChildren) {
    const { user, loading, error, refetch } = useSession();

    const userSessionHeld = user !== null;

    useEffect(() => {
        setUserSessionHeld(userSessionHeld);
    }, [userSessionHeld]);

    const permissions = useMemo(() => (user === null ? [] : permissionsOf(user)), [user]);

    const value = useMemo<AuthContextValue>(
        () => ({ user, permissions, loading, error, retry: refetch }),
        [user, permissions, loading, error, refetch],
    );

    return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}
