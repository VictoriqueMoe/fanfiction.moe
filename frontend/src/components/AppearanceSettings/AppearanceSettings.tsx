import {
    FONT_LABELS,
    SITE_FONTS,
    SITE_TEXT_SIZES,
    TEXT_SIZE_LABELS,
    THEME_LABELS,
    THEME_PREFERENCES,
} from "../../domain/theme";
import { useTheme } from "../../hooks/useTheme";
import type { SiteTextSize, ThemePreference } from "../../types/app";
import { Button } from "../Button/Button";
import { ToggleGroup, type ToggleOption } from "../ToggleGroup/ToggleGroup";
import styles from "./AppearanceSettings.module.css";

const THEMES: readonly ToggleOption<ThemePreference>[] = THEME_PREFERENCES.map(preference => ({
    value: preference,
    label: THEME_LABELS[preference],
}));

const TEXT_SIZES: readonly ToggleOption<SiteTextSize>[] = SITE_TEXT_SIZES.map(size => ({
    value: size,
    label: TEXT_SIZE_LABELS[size],
}));

export function AppearanceSettings() {
    const { preference, setPreference, font, setFont, textSize, setTextSize } = useTheme();

    return (
        <div className={styles.panel}>
            <div className={styles.row}>
                <span className={styles.label}>Light or dark</span>
                <ToggleGroup label="Light or dark" options={THEMES} value={preference} onChange={setPreference} />
            </div>
            <div className={styles.row}>
                <span className={styles.label}>Font</span>
                <div role="group" aria-label="Font" className={styles.fonts}>
                    {SITE_FONTS.map(option => (
                        <Button
                            key={option}
                            size="small"
                            aria-pressed={option === font}
                            className={styles[option]}
                            onClick={() => {
                                setFont(option);
                            }}
                        >
                            {FONT_LABELS[option]}
                        </Button>
                    ))}
                </div>
            </div>
            <div className={styles.row}>
                <span className={styles.label}>Text size</span>
                <ToggleGroup label="Text size" options={TEXT_SIZES} value={textSize} onChange={setTextSize} />
            </div>
        </div>
    );
}
