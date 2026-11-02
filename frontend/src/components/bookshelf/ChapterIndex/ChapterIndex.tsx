import { Link } from "react-router";
import { chapterHref, chapterMark, chapterTitle, countFormat } from "../../../domain/works";
import type { ChapterSummary } from "../../../types/api";
import styles from "./ChapterIndex.module.css";

export type ChapterIndexProps = {
    workId: string;
    chapters: readonly ChapterSummary[];
    progress: number;
    current?: number;
};

const MARK_TEXT = {
    read: ", read",
    current: ", where you are",
    unread: "",
} as const;

export function ChapterIndex({ workId, chapters, progress, current }: ChapterIndexProps) {
    return (
        <ol className={styles.index}>
            {chapters.map(chapter => {
                const mark = chapterMark(chapter.chapter_number, progress);
                const here = current === undefined ? mark === "current" : chapter.chapter_number === current;

                return (
                    <li key={chapter.id}>
                        <Link
                            to={chapterHref(workId, chapter.chapter_number)}
                            aria-current={chapter.chapter_number === current ? "page" : undefined}
                            className={here ? `${styles.entry} ${styles.here}` : styles.entry}
                        >
                            <span className={styles.number}>{chapter.chapter_number}</span>
                            <span dir="auto">
                                {chapterTitle(chapter)}
                                <span className="visually-hidden">{MARK_TEXT[mark]}</span>
                            </span>
                            <span aria-hidden="true" className={styles.leader} />
                            <span className={styles.words}>{countFormat.format(chapter.word_count)}</span>
                        </Link>
                    </li>
                );
            })}
        </ol>
    );
}
