import type {
    ReaderLeading,
    ReaderMeasure,
    ReaderSettings,
    ReaderSize,
    ReaderTypeface,
} from "../../domain/readerSettings";
import { ToggleGroup, type ToggleOption } from "../ToggleGroup/ToggleGroup";
import styles from "./ReaderSettingsPanel.module.css";

export type ReaderSettingsPanelProps = {
    settings: ReaderSettings;
    onChange: (change: Partial<ReaderSettings>) => void;
};

const TYPEFACES: readonly ToggleOption<ReaderTypeface>[] = [
    { value: "serif", label: "Serif" },
    { value: "sans", label: "Sans" },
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
];

const LEADINGS: readonly ToggleOption<ReaderLeading>[] = [
    { value: "compact", label: "Compact" },
    { value: "comfortable", label: "Comfortable" },
    { value: "airy", label: "Airy" },
];

export function ReaderSettingsPanel({ settings, onChange }: ReaderSettingsPanelProps) {
    return (
        <div className={styles.panel}>
            <div className={styles.row}>
                <span className={styles.label}>Typeface</span>
                <ToggleGroup
                    label="Typeface"
                    options={TYPEFACES}
                    value={settings.typeface}
                    onChange={typeface => {
                        onChange({ typeface });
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
        </div>
    );
}
