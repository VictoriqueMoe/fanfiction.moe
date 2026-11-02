import { Link } from "react-router";
import { chapterHref, readingPlace, storyHref } from "../../../domain/works";
import type { ReadingItem } from "../../../types/api";
import { DueStamp } from "../DueStamp/DueStamp";
import styles from "./BorrowerCard.module.css";

export type BorrowerCardProps = {
    title: string;
    borrower: string;
    items: readonly ReadingItem[];
};

export function BorrowerCard({ title, borrower, items }: BorrowerCardProps) {
    return (
        <section aria-labelledby="borrower-card-title" className={styles.card}>
            <div className={styles.head}>
                <h2 id="borrower-card-title" className={styles.title}>
                    {title}
                </h2>
                <span className={styles.borrower}>{borrower}</span>
            </div>
            {items.length === 0 ? (
                <p className={styles.empty}>
                    Every story you start reading is written on this card, so you can pick it up again.
                </p>
            ) : (
                <ul className={styles.list}>
                    {items.map(item => (
                        <li key={item.fanfic.id} className={styles.entry}>
                            <span className={styles.story}>
                                <Link to={storyHref(item.fanfic.id)} dir="auto">
                                    {item.fanfic.title}
                                </Link>
                                <DueStamp>
                                    <span className="visually-hidden">
                                        {readingPlace(item.chapter_number, item.fanfic).label}
                                    </span>
                                    <span aria-hidden="true">
                                        up to ch. {item.chapter_number} of{" "}
                                        {Math.max(item.fanfic.chapter_count, item.chapter_number)}
                                    </span>
                                </DueStamp>
                            </span>
                            <Link
                                to={chapterHref(item.fanfic.id, item.chapter_number)}
                                aria-label={`Resume ${item.fanfic.title}`}
                                className={styles.resume}
                            >
                                Resume
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
}
