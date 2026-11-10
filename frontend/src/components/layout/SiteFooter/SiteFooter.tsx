import { isThemePreference, THEME_LABELS, THEME_PREFERENCES } from "../../../domain/theme";
import { useSiteInfo } from "../../../hooks/useSiteInfo";
import { useTheme } from "../../../hooks/useTheme";
import { AnnouncementsLink } from "../../AnnouncementsLink/AnnouncementsLink";
import { SelectField } from "../../FormField/controls";
import { TextLink } from "../../TextLink/TextLink";
import styles from "./SiteFooter.module.css";

const THEME_OPTIONS = THEME_PREFERENCES.map(preference => ({ value: preference, label: THEME_LABELS[preference] }));

export function SiteFooter() {
    const siteInfo = useSiteInfo();
    const { preference, setPreference } = useTheme();

    return (
        <footer className={styles.footer}>
            <p className={styles.pledge}>Stories here are never sold, licensed or used to train AI.</p>
            <div className={styles.settings}>
                <div className={styles.theme}>
                    <SelectField
                        label="Light or dark"
                        labelHidden
                        value={preference}
                        options={THEME_OPTIONS}
                        onChange={event => {
                            if (isThemePreference(event.target.value)) {
                                setPreference(event.target.value);
                            }
                        }}
                    />
                </div>
            </div>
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
