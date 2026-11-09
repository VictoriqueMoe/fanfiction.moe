import { Link } from "react-router";
import { pageSlots } from "../../domain/paging";
import styles from "./Pagination.module.css";

export type PaginationProps = {
    label: string;
    page: number;
    pageCount: number;
    hrefFor: (page: number) => string;
};

export function Pagination({ label, page, pageCount, hrefFor }: PaginationProps) {
    if (pageCount <= 1) {
        return null;
    }

    return (
        <nav aria-label={label} className={styles.pagination}>
            <ol className={styles.list}>
                <li className={styles.stepSlot}>
                    {page > 1 ? (
                        <Link to={hrefFor(page - 1)} className={styles.step} rel="prev">
                            Previous
                        </Link>
                    ) : (
                        <span className={`${styles.step} ${styles.inactive}`}>Previous</span>
                    )}
                </li>
                {pageSlots(page, pageCount).map(slot =>
                    slot.kind === "gap" ? (
                        <li key={slot.key} className={`${styles.slot} ${styles.gap}`} aria-hidden="true">
                            …
                        </li>
                    ) : (
                        <li key={slot.page} className={styles.slot}>
                            {slot.page === page ? (
                                <span className={`${styles.page} ${styles.current}`} aria-current="page">
                                    {slot.page}
                                </span>
                            ) : (
                                <Link to={hrefFor(slot.page)} className={styles.page} aria-label={`Page ${slot.page}`}>
                                    {slot.page}
                                </Link>
                            )}
                        </li>
                    ),
                )}
                <li className={styles.compact}>
                    Page {page} of {pageCount}
                </li>
                <li className={styles.stepSlot}>
                    {page < pageCount ? (
                        <Link to={hrefFor(page + 1)} className={styles.step} rel="next">
                            Next
                        </Link>
                    ) : (
                        <span className={`${styles.step} ${styles.inactive}`}>Next</span>
                    )}
                </li>
            </ol>
        </nav>
    );
}
