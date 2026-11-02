import type {
    ReaderLayout,
    ReaderLeading,
    ReaderMeasure,
    ReaderSettings,
    ReaderSize,
    ReaderTypeface,
} from "../../domain/readerSettings";
import { THEME_LABELS, THEME_PREFERENCES } from "../../domain/theme";
import { useTheme } from "../../hooks/useTheme";
import type { Look, ThemePreference } from "../../types/app";
import { ToggleGroup, type ToggleOption } from "../ToggleGroup/ToggleGroup";
import styles from "./ReaderSettingsPanel.module.css";

export type ReaderSettingsPanelProps = {
    settings: ReaderSettings;
    onChange: (change: Partial<ReaderSettings>) => void;
};

const TYPEFACES: Readonly<Record<Look, readonly ToggleOption<ReaderTypeface>[]>> = {
    library: [
        { value: "serif", label: "Book" },
        { value: "hand", label: "Handwritten" },
        { value: "sans", label: "Plain" },
    ],
    bookshelf: [
        { value: "serif", label: "Serif" },
        { value: "sans", label: "Sans" },
    ],
};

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
    const { look, preference, setPreference } = useTheme();
    const typefaces = TYPEFACES[look];
    const typeface = typefaces.some(option => option.value === settings.typeface) ? settings.typeface : "serif";

    return (
        <div className={styles.panel}>
            <div className={styles.row}>
                <span className={styles.label}>Typeface</span>
                <ToggleGroup
                    label="Typeface"
                    options={typefaces}
                    value={typeface}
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
                <span className={styles.label}>{look === "library" ? "Paper" : "Light or dark"}</span>
                <ToggleGroup
                    label={look === "library" ? "Paper" : "Light or dark"}
                    options={THEMES}
                    value={preference}
                    onChange={setPreference}
                />
            </div>
        </div>
    );
}
