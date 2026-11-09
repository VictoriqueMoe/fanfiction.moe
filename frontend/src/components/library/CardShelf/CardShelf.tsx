import type { TableViewMode } from "../../../hooks/useTableView";
import type { WorkSummary } from "../../../types/api";
import { IndexCard } from "../IndexCard/IndexCard";
import { ViewList } from "../ViewList/ViewList";
import styles from "./CardShelf.module.css";

export type CardShelfProps = {
    works: readonly WorkSummary[];
    now: Date;
    view?: TableViewMode;
};

export function CardShelf({ works, now, view = "cards" }: CardShelfProps) {
    if (works.length === 0) {
        return null;
    }

    return (
        <ViewList view={view} cardsClassName={styles.shelf}>
            {works.map(work => (
                <li key={work.id}>
                    <IndexCard work={work} now={now} />
                </li>
            ))}
        </ViewList>
    );
}
