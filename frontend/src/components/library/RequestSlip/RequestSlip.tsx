import type { ReactNode } from "react";
import type { TableViewMode } from "../../../hooks/useTableView";
import { ViewList } from "../ViewList/ViewList";
import styles from "./RequestSlip.module.css";

export type RequestSlipProps = {
    stamp: string;
    children: ReactNode;
};

export type RequestSlipListProps = {
    view: TableViewMode;
    children: ReactNode;
};

export function RequestSlipList({ view, children }: RequestSlipListProps) {
    return (
        <ViewList view={view} cardsClassName={styles.slips}>
            {children}
        </ViewList>
    );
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
