import { isThemePreference, THEME_LABELS, THEME_PREFERENCES } from "../../../domain/theme";
import { useSiteInfo } from "../../../hooks/useSiteInfo";
import { useTheme } from "../../../hooks/useTheme";
import { SelectField } from "../../FormField/controls";
import { TextLink } from "../../TextLink/TextLink";
import styles from "./SiteFooter.module.css";

const THEME_OPTIONS = THEME_PREFERENCES.map(preference => ({ value: preference, label: THEME_LABELS[preference] }));

export function SiteFooter() {
    const siteInfo = useSiteInfo();
    const { preference, setPreference } = useTheme();

    return (
        <footer className={styles.footer}>
            <div className={styles.inner}>
                <nav aria-label="About this site" className={styles.links}>
                    <TextLink to="/about" tone="muted">
                        About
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
                </nav>
                <p className={styles.pledge}>
                    Stories here are never sold, licensed or fed to AI. Crawlers that train models are blocked.
                </p>
                <div className={styles.theme}>
                    <SelectField
                        label="Theme"
                        value={preference}
                        options={THEME_OPTIONS}
                        onChange={event => {
                            if (isThemePreference(event.target.value)) {
                                setPreference(event.target.value);
                            }
                        }}
                    />
                </div>
                <p className={styles.version}>Version {siteInfo.version}</p>
            </div>
        </footer>
    );
}
