import { type ContextType, isValidElement, type ReactNode, useContext, useState } from "react";
import { UNSAFE_LocationContext as LocationContext, UNSAFE_RouteContext as RouteContext } from "react-router";
import { useFirstLoadsSettled } from "../../hooks/queries/activity";
import styles from "./HeldOutlet.module.css";

type Page = {
    key: string;
    element: ReactNode;
    location: ContextType<typeof LocationContext>;
};

type RouteMatchProps = {
    match?: { pathname: string; route: { id: string } };
};

function pageKey(outlet: ReactNode): string {
    if (!isValidElement<RouteMatchProps>(outlet) || outlet.props.match === undefined) {
        return "";
    }

    return `${outlet.props.match.route.id} ${outlet.props.match.pathname}`;
}

export function HeldOutlet() {
    const { outlet } = useContext(RouteContext);
    const location = useContext(LocationContext);
    const current: Page = { key: pageKey(outlet), element: outlet, location };
    const [shown, setShown] = useState<Page | null>(null);
    const waiting = shown === null || shown.key !== current.key;
    const settled = useFirstLoadsSettled(waiting ? `${current.key} ${location.location.key}` : null);

    if (waiting && settled) {
        setShown(current);
    }

    if (!waiting && (shown.element !== outlet || shown.location !== location)) {
        setShown(current);
    }

    const pages = shown === null ? [current] : waiting ? [shown, current] : [shown];

    return pages.map(page => {
        const hidden = waiting && page.key === current.key;

        return (
            <div
                key={page.key}
                className={hidden ? styles.waiting : styles.shown}
                aria-hidden={hidden || undefined}
                inert={hidden}
            >
                <LocationContext.Provider value={page.location}>{page.element}</LocationContext.Provider>
            </div>
        );
    });
}
