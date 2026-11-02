import { authorName, countFormat, coverTone, RATING_LABELS } from "../../../domain/works";
import type { WorkSummary } from "../../../types/api";
import styles from "./BookCover.module.css";

export type BookCoverProps = {
    work: WorkSummary;
    size: "thumb" | "shelf" | "large";
};

export function BookCover({ work, size }: BookCoverProps) {
    const art = size === "large" ? work.cover_image_url : (work.cover_thumbnail_url ?? work.cover_image_url);
    const tone = styles[`tone${coverTone(work.id)}`];
    const fandom = work.categories[0]?.name ?? "";

    return (
        <span
            className={[styles.cover, styles[size], art === undefined ? tone : undefined].filter(Boolean).join(" ")}
            aria-hidden="true"
        >
            {art === undefined ? (
                <span className={styles.face}>
                    <span className={styles.title} dir="auto">
                        {work.title}
                    </span>
                    {size !== "thumb" && <span className={styles.author}>{authorName(work.author)}</span>}
                </span>
            ) : (
                <img className={styles.art} src={art} alt="" loading="lazy" />
            )}
            <span className={`${styles.obi} ${styles[work.rating]}`}>
                {size !== "thumb" && (
                    <>
                        <span className={styles.fandom}>{fandom}</span>
                        <span>
                            {RATING_LABELS[work.rating]}, {countFormat.format(Math.round(work.word_count / 1000))}k
                            words
                        </span>
                    </>
                )}
            </span>
        </span>
    );
}
