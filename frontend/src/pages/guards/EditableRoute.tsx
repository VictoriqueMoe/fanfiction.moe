import { Navigate, Outlet } from "react-router";
import { type EditableResource, useEditable } from "../../hooks/useEditable";

export type EditableRouteProps = {
    resource: EditableResource;
};

export function EditableRoute({ resource }: EditableRouteProps) {
    const { loading, allowed } = useEditable(resource);

    if (loading) {
        return <p role="status">Loading…</p>;
    }

    if (!allowed) {
        return <Navigate to="/" replace />;
    }

    return <Outlet />;
}
