import type { WorkSummary } from "../../../types/api";
import { IndexCard } from "../IndexCard/IndexCard";
import styles from "./CardShelf.module.css";

export type CardShelfProps = {
    works: readonly WorkSummary[];
    now: Date;
};

export function CardShelf({ works, now }: CardShelfProps) {
    if (works.length === 0) {
        return null;
    }

    return (
        <ol className={styles.shelf}>
            {works.map(work => (
                <li key={work.id}>
                    <IndexCard work={work} now={now} />
                </li>
            ))}
        </ol>
    );
}
