import type { ReactNode } from "react";
import { useSiteInfoState } from "../../hooks/useSiteInfo";

type SiteGateProps = {
    children: ReactNode;
};

export function SiteGate({ children }: SiteGateProps) {
    const { siteInfo, loading, error, retry } = useSiteInfoState();

    if (siteInfo !== null) {
        return children;
    }

    if (loading) {
        return <p role="status">Loading…</p>;
    }

    return (
        <main>
            <h1>This site could not load</h1>
            <p role="alert">{error?.message ?? "The server did not answer."}</p>
            <button
                type="button"
                onClick={() => {
                    retry().catch(() => undefined);
                }}
            >
                Try again
            </button>
        </main>
    );
}
