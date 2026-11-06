import { Suspense } from "react";
import { Outlet } from "react-router";
import { useNetworkBusy } from "../../../hooks/queries/activity";
import { useLiveUpdates } from "../../../hooks/useLiveUpdates";
import { AccountBanners } from "../../AccountBanners/AccountBanners";
import { LoadingBar } from "../../LoadingBar/LoadingBar";
import { StaleVersionBanner } from "../../StaleVersionBanner/StaleVersionBanner";
import { SiteFooter } from "../SiteFooter/SiteFooter";
import { SiteHeader } from "../SiteHeader/SiteHeader";
import styles from "./AppLayout.module.css";

export function AppLayout() {
    useLiveUpdates();
    const busy = useNetworkBusy();

    return (
        <div className={styles.shell}>
            <LoadingBar active={busy} />
            <a href="#main-content" className="skip-link">
                Skip to content
            </a>
            <SiteHeader />
            <main id="main-content" tabIndex={-1} className={styles.main}>
                <StaleVersionBanner />
                <AccountBanners />
                <Suspense fallback={<LoadingBar active />}>
                    <Outlet />
                </Suspense>
            </main>
            <SiteFooter />
        </div>
    );
}
