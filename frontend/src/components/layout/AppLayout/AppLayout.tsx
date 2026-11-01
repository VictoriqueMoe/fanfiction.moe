import { Suspense } from "react";
import { Outlet } from "react-router";
import { SiteFooter } from "../SiteFooter/SiteFooter";
import { SiteHeader } from "../SiteHeader/SiteHeader";
import styles from "./AppLayout.module.css";

export function AppLayout() {
    return (
        <div className={styles.shell}>
            <a href="#main-content" className="skip-link">
                Skip to content
            </a>
            <SiteHeader />
            <main id="main-content" tabIndex={-1} className={styles.main}>
                <Suspense fallback={<p role="status">Loading…</p>}>
                    <Outlet />
                </Suspense>
            </main>
            <SiteFooter />
        </div>
    );
}
