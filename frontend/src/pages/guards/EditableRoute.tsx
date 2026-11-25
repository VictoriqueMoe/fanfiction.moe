import { Navigate } from "react-router";
import { HeldOutlet } from "../../components/HeldOutlet/HeldOutlet";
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

    return <HeldOutlet />;
}
