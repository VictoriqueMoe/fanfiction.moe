import { Suspense } from "react";
import { Outlet } from "react-router";
import { useNetworkBusy } from "../../../hooks/queries/activity";
import { useIsMobile } from "../../../hooks/useIsMobile";
import { useLiveUpdates } from "../../../hooks/useLiveUpdates";
import { useSiteInfo } from "../../../hooks/useSiteInfo";
import { AccountBanners } from "../../AccountBanners/AccountBanners";
import { Banner } from "../../Banner/Banner";
import { InstallPrompt } from "../../InstallPrompt/InstallPrompt";
import { LoadingBar } from "../../LoadingBar/LoadingBar";
import { StaleVersionBanner } from "../../StaleVersionBanner/StaleVersionBanner";
import { MobileHeader } from "../MobileHeader/MobileHeader";
import { SiteFooter } from "../SiteFooter/SiteFooter";
import { SiteHeader } from "../SiteHeader/SiteHeader";
import styles from "./AppLayout.module.css";

export function AppLayout() {
    useLiveUpdates();
    const isMobile = useIsMobile();
    const busy = useNetworkBusy();
    const { announcement_banner: notice } = useSiteInfo();

    return (
        <div className={styles.shell}>
            <LoadingBar active={busy} />
            <a href="#main-content" className="skip-link">
                Skip to content
            </a>
            {isMobile ? <MobileHeader /> : <SiteHeader />}
            <main id="main-content" tabIndex={-1} className={styles.main}>
                <StaleVersionBanner />
                {notice.trim() !== "" && (
                    <Banner tone="info" title="Notice">
                        <span dir="auto">{notice}</span>
                    </Banner>
                )}
                <AccountBanners />
                <InstallPrompt />
                <Suspense fallback={<LoadingBar active />}>
                    <Outlet />
                </Suspense>
            </main>
            <SiteFooter />
        </div>
    );
}
