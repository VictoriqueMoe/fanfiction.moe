import { Link } from "react-router";
import styles from "./Pagination.module.css";

export type PaginationProps = {
    label: string;
    page: number;
    pageCount: number;
    hrefFor: (page: number) => string;
};

function visiblePages(page: number, pageCount: number): number[] {
    const pages = new Set([1, pageCount, page - 1, page, page + 1]);

    return [...pages].filter(candidate => candidate >= 1 && candidate <= pageCount).sort((a, b) => a - b);
}

export function Pagination({ label, page, pageCount, hrefFor }: PaginationProps) {
    if (pageCount <= 1) {
        return null;
    }

    const pages = visiblePages(page, pageCount);

    return (
        <nav aria-label={label} className={styles.pagination}>
            <ol className={styles.list}>
                <li>
                    {page > 1 ? (
                        <Link to={hrefFor(page - 1)} className={styles.step} rel="prev">
                            Previous
                        </Link>
                    ) : (
                        <span className={`${styles.step} ${styles.inactive}`}>Previous</span>
                    )}
                </li>
                {pages.map((candidate, index) => (
                    <li key={candidate} className={styles.item}>
                        {index > 0 && candidate - pages[index - 1] > 1 && (
                            <span className={styles.gap} aria-hidden="true">
                                …
                            </span>
                        )}
                        {candidate === page ? (
                            <span className={`${styles.page} ${styles.current}`} aria-current="page">
                                {candidate}
                            </span>
                        ) : (
                            <Link to={hrefFor(candidate)} className={styles.page} aria-label={`Page ${candidate}`}>
                                {candidate}
                            </Link>
                        )}
                    </li>
                ))}
                <li>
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
