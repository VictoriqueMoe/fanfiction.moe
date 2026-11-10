import type { ReactNode } from "react";
import { useIsMobile } from "../../../hooks/useIsMobile";
import type { TableViewMode } from "../../../hooks/useTableView";
import styles from "./ViewList.module.css";

export type ViewListProps = {
    view: TableViewMode;
    cardsClassName: string;
    children: ReactNode;
};

export function ViewList({ view, cardsClassName, children }: ViewListProps) {
    const isMobile = useIsMobile();

    if (view === "list" && isMobile) {
        return (
            <ol data-view="compact" className={styles.compact}>
                {children}
            </ol>
        );
    }

    return (
        <ol data-view={view} className={view === "list" ? styles.rows : cardsClassName}>
            {children}
        </ol>
    );
}
