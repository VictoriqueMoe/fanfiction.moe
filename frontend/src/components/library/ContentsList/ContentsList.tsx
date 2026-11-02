import { Link } from "react-router";
import { chapterHref, chapterMark, chapterTitle, countFormat } from "../../../domain/works";
import type { ChapterSummary } from "../../../types/api";
import styles from "./ContentsList.module.css";

export type ContentsListProps = {
    workId: string;
    chapters: readonly ChapterSummary[];
    progress: number;
    current?: number;
    compact?: boolean;
};

const MARK_TEXT = {
    read: ", read",
    current: ", where you are",
    unread: "",
} as const;

export function ContentsList({ workId, chapters, progress, current, compact = false }: ContentsListProps) {
    return (
        <ol className={compact ? `${styles.list} ${styles.compact}` : styles.list}>
            {chapters.map(chapter => {
                const mark = chapterMark(chapter.chapter_number, progress);

                return (
                    <li key={chapter.id}>
                        <Link
                            to={chapterHref(workId, chapter.chapter_number)}
                            aria-current={chapter.chapter_number === current ? "page" : undefined}
                            className={styles.row}
                        >
                            <span aria-hidden="true" className={styles.mark}>
                                {mark === "read" && (
                                    <svg className={styles.tick} viewBox="0 0 20 18">
                                        <path d="M2 10c2 1 4 4 5 6 3-6 7-11 11-14" />
                                    </svg>
                                )}
                                {mark === "current" && (
                                    <svg className={styles.pen} viewBox="0 0 24 24">
                                        <path d="M16 3l5 5L9 20l-6 1 1-6z" />
                                    </svg>
                                )}
                            </span>
                            <span className={styles.number}>{chapter.chapter_number}</span>
                            <span className={styles.title} dir="auto">
                                {chapterTitle(chapter)}
                                <span className="visually-hidden">{MARK_TEXT[mark]}</span>
                            </span>
                            {!compact && <span className={styles.words}>{countFormat.format(chapter.word_count)}</span>}
                        </Link>
                    </li>
                );
            })}
        </ol>
    );
}
