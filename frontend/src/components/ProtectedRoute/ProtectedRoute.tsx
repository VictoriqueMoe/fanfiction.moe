import type { ReactNode } from "react";
import { Navigate, Outlet, useLocation } from "react-router";
import type { StaffPermission } from "../../domain/permissions";
import { returnState } from "../../domain/returnTo";
import { useAuth } from "../../hooks/useAuth";
import { Button } from "../Button/Button";
import { ButtonLink } from "../Button/ButtonLink";
import { StatusPage } from "../StatusPage/StatusPage";

type ProtectedRouteProps = {
    permission?: StaffPermission;
    children?: ReactNode;
};

export function ProtectedRoute({ permission, children }: ProtectedRouteProps) {
    const { user, permissions, loading, error, retry } = useAuth();
    const location = useLocation();

    if (loading) {
        return <p role="status">Checking your login…</p>;
    }

    if (user === null && error !== null) {
        return (
            <StatusPage
                title="We could not check your login"
                actions={
                    <Button
                        variant="primary"
                        onClick={() => {
                            retry().catch(() => undefined);
                        }}
                    >
                        Try again
                    </Button>
                }
            >
                <p>{error.message}</p>
            </StatusPage>
        );
    }

    if (user === null) {
        return <Navigate to="/login" replace state={returnState(location.pathname, location.search)} />;
    }

    if (permission !== undefined && !permissions.includes(permission)) {
        return (
            <StatusPage title="You cannot open this page" actions={<ButtonLink to="/">Go to the home page</ButtonLink>}>
                <p>Your account does not have access to it.</p>
            </StatusPage>
        );
    }

    return children ?? <Outlet />;
}
