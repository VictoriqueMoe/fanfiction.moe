import { Suspense } from "react";
import { Outlet } from "react-router";
import { useLiveUpdates } from "../../../hooks/useLiveUpdates";
import { AccountBanners } from "../../AccountBanners/AccountBanners";
import { StaleVersionBanner } from "../../StaleVersionBanner/StaleVersionBanner";
import { SiteFooter } from "../SiteFooter/SiteFooter";
import { SiteHeader } from "../SiteHeader/SiteHeader";
import styles from "./AppLayout.module.css";

export function AppLayout() {
    useLiveUpdates();

    return (
        <div className={styles.shell}>
            <a href="#main-content" className="skip-link">
                Skip to content
            </a>
            <SiteHeader />
            <main id="main-content" tabIndex={-1} className={styles.main}>
                <StaleVersionBanner />
                <AccountBanners />
                <Suspense fallback={<p role="status">Loading…</p>}>
                    <Outlet />
                </Suspense>
            </main>
            <SiteFooter />
        </div>
    );
}
