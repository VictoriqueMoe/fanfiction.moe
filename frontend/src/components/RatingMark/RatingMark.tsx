import { RATING_LABELS, RATING_SHORT } from "../../domain/works";
import type { Rating } from "../../types/api";
import styles from "./RatingMark.module.css";

export type RatingMarkProps = {
    rating: Rating;
    filled?: boolean;
    className?: string;
};

export function RatingMark({ rating, filled = false, className }: RatingMarkProps) {
    return (
        <span
            className={[styles.mark, styles[rating], filled ? styles.filled : undefined, className]
                .filter(Boolean)
                .join(" ")}
        >
            <span className={styles.letter} aria-hidden="true">
                {RATING_SHORT[rating]}
            </span>
            <span>{RATING_LABELS[rating]}</span>
        </span>
    );
}
