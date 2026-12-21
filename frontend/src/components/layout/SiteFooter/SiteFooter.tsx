import { useSiteInfo } from "../../../hooks/useSiteInfo";
import { AnnouncementsLink } from "../../AnnouncementsLink/AnnouncementsLink";
import { TextLink } from "../../TextLink/TextLink";
import styles from "./SiteFooter.module.css";

export function SiteFooter() {
    const siteInfo = useSiteInfo();

    return (
        <footer className={styles.footer}>
            <p className={styles.pledge}>Stories here are never sold, licensed or used to train AI.</p>
            <nav aria-label="About this site" className={styles.links}>
                <TextLink to="/about" tone="muted">
                    About
                </TextLink>
                <AnnouncementsLink tone="muted" />
                <TextLink to="/help" tone="muted">
                    Help
                </TextLink>
                <TextLink to="/terms" tone="muted">
                    Terms
                </TextLink>
                <TextLink to="/privacy" tone="muted">
                    Privacy
                </TextLink>
                <TextLink to="/content-policy" tone="muted">
                    Content policy
                </TextLink>
                {siteInfo.app_download_url !== "" && (
                    <TextLink to={siteInfo.app_download_url} tone="muted" newTab>
                        Android app
                    </TextLink>
                )}
                <TextLink to="https://github.com/VictoriqueMoe/fanfiction.moe" tone="muted" newTab>
                    Source code on GitHub
                </TextLink>
                <TextLink to="https://comicvine.gamespot.com/" tone="muted">
                    Comic data from Comic Vine
                </TextLink>
                <TextLink to="https://www.tvmaze.com/" tone="muted">
                    TV data from TVmaze
                </TextLink>
                <span className={styles.version}>Version {siteInfo.version}</span>
            </nav>
        </footer>
    );
}
