import type { ReactNode } from "react";
import type { ReaderSettings } from "../../domain/readerSettings";
import styles from "./ReaderText.module.css";

export type ReaderTextProps = {
    settings: ReaderSettings;
    children: ReactNode;
};

export function ReaderText({ settings, children }: ReaderTextProps) {
    return (
        <div
            className={styles.text}
            data-typeface={settings.typeface}
            data-size={settings.size}
            data-measure={settings.measure}
            data-leading={settings.leading}
        >
            {children}
        </div>
    );
}
