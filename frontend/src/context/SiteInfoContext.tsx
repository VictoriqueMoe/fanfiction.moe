import { type PropsWithChildren, useEffect, useMemo, useRef } from "react";
import { useSiteInfoQuery } from "../hooks/queries/site";
import { SiteInfoContext, type SiteInfoContextValue } from "./siteInfoContextValue";

const MIN_REFETCH_INTERVAL_MS = 2000;

export function SiteInfoProvider({ children }: PropsWithChildren) {
    const { siteInfo, loading, error, refresh, dataUpdatedAt } = useSiteInfoQuery();

    const dataUpdatedAtRef = useRef(dataUpdatedAt);
    useEffect(() => {
        dataUpdatedAtRef.current = dataUpdatedAt;
    }, [dataUpdatedAt]);

    useEffect(() => {
        function handleVisibility() {
            if (document.visibilityState !== "visible") {
                return;
            }
            if (Date.now() - dataUpdatedAtRef.current < MIN_REFETCH_INTERVAL_MS) {
                return;
            }

            refresh().catch(() => undefined);
        }
        document.addEventListener("visibilitychange", handleVisibility);
        return () => {
            document.removeEventListener("visibilitychange", handleVisibility);
        };
    }, [refresh]);

    const value = useMemo<SiteInfoContextValue>(
        () => ({ siteInfo, loading, error, retry: refresh }),
        [siteInfo, loading, error, refresh],
    );

    return <SiteInfoContext.Provider value={value}>{children}</SiteInfoContext.Provider>;
}
