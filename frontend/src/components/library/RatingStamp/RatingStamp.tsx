import { RATING_LABELS, RATING_STAMPS } from "../../../domain/works";
import type { Rating } from "../../../types/api";
import styles from "./RatingStamp.module.css";

export type RatingStampProps = {
    rating: Rating;
    size?: "small" | "medium" | "large";
    className?: string;
};

export function RatingStamp({ rating, size = "medium", className }: RatingStampProps) {
    const [top, bottom] = RATING_STAMPS[rating];

    return (
        <span className={[styles.stamp, styles[rating], styles[size], className].filter(Boolean).join(" ")}>
            <span aria-hidden="true">
                {top}
                <br />
                {bottom}
            </span>
            <span className="visually-hidden">Rated {RATING_LABELS[rating]}</span>
        </span>
    );
}
