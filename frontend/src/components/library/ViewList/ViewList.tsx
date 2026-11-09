import type { ReactNode } from "react";
import type { TableViewMode } from "../../../hooks/useTableView";
import styles from "./ViewList.module.css";

export type ViewListProps = {
    view: TableViewMode;
    cardsClassName: string;
    children: ReactNode;
};

export function ViewList({ view, cardsClassName, children }: ViewListProps) {
    return (
        <ol data-view={view} className={view === "list" ? styles.rows : cardsClassName}>
            {children}
        </ol>
    );
}
