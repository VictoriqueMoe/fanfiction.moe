import type { ReactNode } from "react";
import styles from "./PaperSheet.module.css";

export type PaperSheetProps = {
    children: ReactNode;
    label?: string;
    labelledBy?: string;
    className?: string;
};

export function PaperSheet({ children, label, labelledBy, className }: PaperSheetProps) {
    return (
        <section
            aria-label={label}
            aria-labelledby={labelledBy}
            className={className === undefined ? styles.sheet : `${styles.sheet} ${className}`}
        >
            {children}
        </section>
    );
}
