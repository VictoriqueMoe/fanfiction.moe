import type { ReactNode } from "react";
import styles from "./RequestSlip.module.css";

export type RequestSlipProps = {
    stamp: string;
    children: ReactNode;
};

export type RequestSlipListProps = {
    children: ReactNode;
};

export function RequestSlipList({ children }: RequestSlipListProps) {
    return <ul className={styles.slips}>{children}</ul>;
}

export function RequestSlip({ stamp, children }: RequestSlipProps) {
    return (
        <li className={styles.slip}>
            <span className={styles.stamp} aria-hidden="true">
                {stamp}
            </span>
            {children}
        </li>
    );
}
