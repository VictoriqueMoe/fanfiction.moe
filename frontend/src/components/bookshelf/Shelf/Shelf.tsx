import type { ReactNode } from "react";
import { Link } from "react-router";
import styles from "./Shelf.module.css";

export type ShelfProps = {
    id: string;
    title: string;
    note?: string;
    more?: { to: string; label: string };
    children: ReactNode;
};

export function Shelf({ id, title, note, more, children }: ShelfProps) {
    return (
        <section aria-labelledby={id} className={styles.shelf}>
            <div className={styles.head}>
                <h2 id={id} className={styles.title}>
                    {title}
                </h2>
                {note !== undefined && <span className={styles.note}>{note}</span>}
                {more !== undefined && (
                    <Link to={more.to} className={styles.more}>
                        {more.label}
                    </Link>
                )}
            </div>
            <ul className={styles.row}>{children}</ul>
        </section>
    );
}
