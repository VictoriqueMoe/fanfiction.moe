import type {
    ReaderLayout,
    ReaderLeading,
    ReaderMeasure,
    ReaderSettings,
    ReaderSize,
    ReaderTypeface,
} from "../../domain/readerSettings";
import { FONT_LABELS, THEME_LABELS, THEME_PREFERENCES } from "../../domain/theme";
import { useTheme } from "../../hooks/useTheme";
import type { ThemePreference } from "../../types/app";
import { ToggleGroup, type ToggleOption } from "../ToggleGroup/ToggleGroup";
import styles from "./ReaderSettingsPanel.module.css";

export type ReaderSettingsPanelProps = {
    settings: ReaderSettings;
    onChange: (change: Partial<ReaderSettings>) => void;
};

const TYPEFACES: readonly ToggleOption<ReaderTypeface>[] = [
    { value: "serif", label: "Book" },
    { value: "hand", label: "Handwritten" },
];

const SIZES: readonly ToggleOption<ReaderSize>[] = [
    { value: "small", label: "Small" },
    { value: "medium", label: "Medium" },
    { value: "large", label: "Large" },
    { value: "huge", label: "Huge" },
];

const MEASURES: readonly ToggleOption<ReaderMeasure>[] = [
    { value: "narrow", label: "Narrow" },
    { value: "medium", label: "Medium" },
    { value: "wide", label: "Wide" },
    { value: "full", label: "Full" },
];

const LEADINGS: readonly ToggleOption<ReaderLeading>[] = [
    { value: "compact", label: "Compact" },
    { value: "comfortable", label: "Comfortable" },
    { value: "airy", label: "Airy" },
];

const LAYOUTS: readonly ToggleOption<ReaderLayout>[] = [
    { value: "pages", label: "Turn pages" },
    { value: "scroll", label: "Scroll" },
];

const THEMES: readonly ToggleOption<ThemePreference>[] = THEME_PREFERENCES.map(preference => ({
    value: preference,
    label: THEME_LABELS[preference],
}));

export function ReaderSettingsPanel({ settings, onChange }: ReaderSettingsPanelProps) {
    const { preference, setPreference, font } = useTheme();

    const typefaces: readonly ToggleOption<ReaderTypeface>[] = [
        ...TYPEFACES,
        { value: "sans", label: FONT_LABELS[font] },
    ];

    return (
        <div className={styles.panel}>
            <div className={styles.row}>
                <span className={styles.label}>Typeface</span>
                <ToggleGroup
                    label="Typeface"
                    options={typefaces}
                    value={settings.typeface}
                    onChange={next => {
                        onChange({ typeface: next });
                    }}
                />
            </div>
            <div className={styles.row}>
                <span className={styles.label}>Text size</span>
                <ToggleGroup
                    label="Text size"
                    options={SIZES}
                    value={settings.size}
                    onChange={size => {
                        onChange({ size });
                    }}
                />
            </div>
            <div className={styles.row}>
                <span className={styles.label}>Line width</span>
                <ToggleGroup
                    label="Line width"
                    options={MEASURES}
                    value={settings.measure}
                    onChange={measure => {
                        onChange({ measure });
                    }}
                />
            </div>
            <div className={styles.row}>
                <span className={styles.label}>Line spacing</span>
                <ToggleGroup
                    label="Line spacing"
                    options={LEADINGS}
                    value={settings.leading}
                    onChange={leading => {
                        onChange({ leading });
                    }}
                />
            </div>
            <div className={styles.row}>
                <span className={styles.label}>Chapters</span>
                <ToggleGroup
                    label="Chapters"
                    options={LAYOUTS}
                    value={settings.layout}
                    onChange={layout => {
                        onChange({ layout });
                    }}
                />
            </div>
            <div className={styles.row}>
                <span className={styles.label}>Paper</span>
                <ToggleGroup label="Paper" options={THEMES} value={preference} onChange={setPreference} />
            </div>
        </div>
    );
}
