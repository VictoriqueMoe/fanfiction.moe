import type { ReactNode } from "react";
import { useSiteInfoState } from "../../hooks/useSiteInfo";
import { Button } from "../Button/Button";
import { StatusPage } from "../StatusPage/StatusPage";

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
        <StatusPage
            standalone
            title="This site could not load"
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
            <p role="alert">{error?.message ?? "The server did not answer."}</p>
        </StatusPage>
    );
}
