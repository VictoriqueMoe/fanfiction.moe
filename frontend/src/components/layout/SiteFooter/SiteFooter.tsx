import { useSiteInfo } from "../../../hooks/useSiteInfo";
import { AnnouncementsLink } from "../../AnnouncementsLink/AnnouncementsLink";
import { TextLink } from "../../TextLink/TextLink";
import styles from "./SiteFooter.module.css";

export function SiteFooter() {
    const siteInfo = useSiteInfo();

    return (
        <footer className={styles.footer}>
            <nav aria-label="About this site" className={styles.groups}>
                <section aria-labelledby="footer-site" className={styles.group}>
                    <h2 id="footer-site" className={styles.heading}>
                        The site
                    </h2>
                    <TextLink to="/about" tone="muted">
                        About
                    </TextLink>
                    <AnnouncementsLink tone="muted" />
                    <TextLink to="/help" tone="muted">
                        Help
                    </TextLink>
                </section>
                <section aria-labelledby="footer-rules" className={styles.group}>
                    <h2 id="footer-rules" className={styles.heading}>
                        Rules
                    </h2>
                    <TextLink to="/terms" tone="muted">
                        Terms
                    </TextLink>
                    <TextLink to="/privacy" tone="muted">
                        Privacy
                    </TextLink>
                    <TextLink to="/content-policy" tone="muted">
                        Content policy
                    </TextLink>
                </section>
                {siteInfo.app_download_url !== "" && (
                    <section aria-labelledby="footer-app" className={styles.group}>
                        <h2 id="footer-app" className={styles.heading}>
                            Get the app
                        </h2>
                        <TextLink to="/app" tone="muted">
                            Android app
                        </TextLink>
                    </section>
                )}
                <section aria-labelledby="footer-credits" className={styles.group}>
                    <h2 id="footer-credits" className={styles.heading}>
                        Credits
                    </h2>
                    <TextLink to="https://github.com/VictoriqueMoe/fanfiction.moe" tone="muted" newTab>
                        Source code on GitHub
                    </TextLink>
                    <TextLink to="https://comicvine.gamespot.com/" tone="muted">
                        Comic data from Comic Vine
                    </TextLink>
                    <TextLink to="https://www.tvmaze.com/" tone="muted">
                        TV data from TVmaze
                    </TextLink>
                </section>
            </nav>
            <div className={styles.end}>
                <p>Stories here are never sold, licensed or used to train AI.</p>
                <span className={styles.version}>Version {siteInfo.version}</span>
            </div>
        </footer>
    );
}
