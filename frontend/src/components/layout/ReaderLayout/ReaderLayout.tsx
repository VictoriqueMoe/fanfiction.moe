import { Suspense } from "react";
import { Outlet } from "react-router";
import { useNetworkBusy } from "../../../hooks/queries/activity";
import { useLiveUpdates } from "../../../hooks/useLiveUpdates";
import { AccountBanners } from "../../AccountBanners/AccountBanners";
import { LoadingBar } from "../../LoadingBar/LoadingBar";
import { StaleVersionBanner } from "../../StaleVersionBanner/StaleVersionBanner";
import styles from "./ReaderLayout.module.css";

export function ReaderLayout() {
    useLiveUpdates();
    const busy = useNetworkBusy();

    return (
        <div className={styles.shell}>
            <LoadingBar active={busy} />
            <a href="#main-content" className="skip-link">
                Skip to content
            </a>
            <main id="main-content" tabIndex={-1} className={styles.main}>
                <StaleVersionBanner />
                <AccountBanners />
                <Suspense fallback={<LoadingBar active />}>
                    <Outlet />
                </Suspense>
            </main>
        </div>
    );
}
