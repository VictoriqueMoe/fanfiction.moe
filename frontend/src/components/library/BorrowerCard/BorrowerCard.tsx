import { Link } from "react-router";
import { chapterHref, chapterToRead, readingPlace, storyHref } from "../../../domain/works";
import { useForgetReading } from "../../../hooks/mutations/works";
import type { ReadingItem } from "../../../types/api";
import { errorMessage } from "../../../utils/errorMessage";
import { Banner } from "../../Banner/Banner";
import { Button } from "../../Button/Button";
import { TextLink } from "../../TextLink/TextLink";
import { DueStamp } from "../DueStamp/DueStamp";
import styles from "./BorrowerCard.module.css";

export type BorrowerCardProps = {
    title: string;
    borrower: string;
    items: readonly ReadingItem[];
};

export function BorrowerCard({ title, borrower, items }: BorrowerCardProps) {
    const forgetReading = useForgetReading();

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
                <>
                    <ul className={styles.list}>
                        {items.map(item => {
                            const next = chapterToRead(item, item.fanfic.chapter_count);

                            return (
                                <li key={item.fanfic.id} className={styles.entry}>
                                    <span className={styles.story}>
                                        <Link to={storyHref(item.fanfic.id)} dir="auto">
                                            {item.fanfic.title}
                                        </Link>
                                        <DueStamp>
                                            <span className="visually-hidden">
                                                {readingPlace(next, item.fanfic).label}
                                            </span>
                                            <span aria-hidden="true">
                                                up to ch. {next} of {Math.max(item.fanfic.chapter_count, next)}
                                            </span>
                                        </DueStamp>
                                    </span>
                                    <span className={styles.tools}>
                                        <Link
                                            to={chapterHref(item.fanfic.id, next)}
                                            aria-label={`Resume ${item.fanfic.title}`}
                                            className={styles.resume}
                                        >
                                            Resume
                                        </Link>
                                        <Button
                                            size="small"
                                            variant="ghost"
                                            aria-label={`Close ${item.fanfic.title}`}
                                            disabled={forgetReading.isPending}
                                            onClick={() => {
                                                forgetReading.mutate(item.fanfic.id);
                                            }}
                                        >
                                            Close
                                        </Button>
                                    </span>
                                </li>
                            );
                        })}
                    </ul>
                    <p className={styles.more}>
                        <TextLink to="/shelf/reading">Every story in progress</TextLink>
                    </p>
                </>
            )}
            {forgetReading.error !== null && (
                <Banner tone="danger">{errorMessage(forgetReading.error, "That story could not be closed.")}</Banner>
            )}
        </section>
    );
}
