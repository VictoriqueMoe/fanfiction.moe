import { finishedReading, readingMark } from "../../../domain/works";
import type { ReadingState } from "../../../types/api";
import styles from "./ReadingMark.module.css";

export type ReadingMarkProps = {
    reading: ReadingState | undefined;
    chapterCount: number;
};

export function ReadingMark({ reading, chapterCount }: ReadingMarkProps) {
    const label = readingMark(reading, chapterCount);
    if (reading === undefined || label === null) {
        return null;
    }

    const finished = finishedReading(reading, chapterCount);

    return (
        <span className={finished ? styles.read : styles.reading}>
            {finished && (
                <svg aria-hidden="true" className={styles.tick} viewBox="0 0 20 18">
                    <path d="M2 10c2 1 4 4 5 6 3-6 7-11 11-14" />
                </svg>
            )}
            {label}
        </span>
    );
}
