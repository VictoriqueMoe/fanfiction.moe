import { useSiteInfo } from "../../hooks/useSiteInfo";
import { Banner } from "../Banner/Banner";
import { Button } from "../Button/Button";
import styles from "./StaleVersionBanner.module.css";

export function StaleVersionBanner() {
    const siteInfo = useSiteInfo();
    const bundleVersion = __APP_VERSION__;

    if (bundleVersion === "dev" || !siteInfo.version || siteInfo.version === "dev") {
        return null;
    }

    if (siteInfo.version === bundleVersion) {
        return null;
    }

    return (
        <div className={styles.banner}>
            <Banner tone="info" title="A new version of the site is available">
                <p>Reload to update. Copy anything you are writing first.</p>
                <Button size="small" className={styles.action} onClick={() => window.location.reload()}>
                    Reload now
                </Button>
            </Banner>
        </div>
    );
}
