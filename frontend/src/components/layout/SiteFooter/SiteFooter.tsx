import { LOOK_LABELS, LOOKS } from "../../../domain/look";
import { isThemePreference, THEME_LABELS, THEME_PREFERENCES } from "../../../domain/theme";
import { useSiteInfo } from "../../../hooks/useSiteInfo";
import { useTheme } from "../../../hooks/useTheme";
import { SelectField } from "../../FormField/controls";
import { TextLink } from "../../TextLink/TextLink";
import { ToggleGroup } from "../../ToggleGroup/ToggleGroup";
import styles from "./SiteFooter.module.css";

const THEME_OPTIONS = THEME_PREFERENCES.map(preference => ({ value: preference, label: THEME_LABELS[preference] }));

const LOOK_OPTIONS = LOOKS.map(look => ({ value: look, label: LOOK_LABELS[look] }));

export function SiteFooter() {
    const siteInfo = useSiteInfo();
    const { preference, setPreference, look, setLook } = useTheme();

    return (
        <footer className={styles.footer}>
            <p className={styles.pledge}>Stories here are never sold, licensed or used to train AI.</p>
            <div className={styles.settings}>
                <ToggleGroup label="Look" options={LOOK_OPTIONS} value={look} onChange={setLook} />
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
                <TextLink to="/terms" tone="muted">
                    Terms
                </TextLink>
                <TextLink to="/privacy" tone="muted">
                    Privacy
                </TextLink>
                <TextLink to="/content-policy" tone="muted">
                    Content policy
                </TextLink>
                <span className={styles.version}>Version {siteInfo.version}</span>
            </nav>
        </footer>
    );
}
