import { Link } from "react-router";
import { chapterHref, chapterMark, chapterTitle, countFormat } from "../../../domain/works";
import type { ChapterSummary, ReadingState } from "../../../types/api";
import { Button } from "../../Button/Button";
import { TextLink } from "../../TextLink/TextLink";
import styles from "./ContentsList.module.css";

export type ReadUpTo = {
    mark: (chapterNumber: number) => void;
    unmark: (chapterNumber: number) => void;
    pending: boolean;
};

export type ContentsListProps = {
    workId: string;
    chapters: readonly ChapterSummary[];
    reading: ReadingState;
    current?: number;
    compact?: boolean;
    editable?: boolean;
    readUpTo?: ReadUpTo;
};

const MARK_TEXT = {
    read: ", read",
    current: ", where you are",
    unread: "",
} as const;

export function ContentsList({
    workId,
    chapters,
    reading,
    current,
    compact = false,
    editable = false,
    readUpTo,
}: ContentsListProps) {
    const classes = [
        styles.list,
        compact ? styles.compact : "",
        editable ? styles.editable : "",
        readUpTo === undefined ? "" : styles.markable,
    ];

    return (
        <ol className={classes.filter(Boolean).join(" ")}>
            {chapters.map(chapter => {
                const mark = chapterMark(chapter.chapter_number, reading);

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
                        {editable && chapter.waiting_pictures > 0 && (
                            <span className={styles.waiting}>
                                {chapter.waiting_pictures === 1
                                    ? "1 picture to upload"
                                    : `${chapter.waiting_pictures} pictures to upload`}
                            </span>
                        )}
                        {readUpTo !== undefined && (
                            <span className={styles.slot}>
                                {mark === "read" ? (
                                    <Button
                                        size="small"
                                        variant="ghost"
                                        disabled={readUpTo.pending}
                                        onClick={() => {
                                            readUpTo.unmark(chapter.chapter_number);
                                        }}
                                    >
                                        Mark unread from here
                                        <span className="visually-hidden">, chapter {chapter.chapter_number}</span>
                                    </Button>
                                ) : (
                                    <Button
                                        size="small"
                                        variant="ghost"
                                        disabled={readUpTo.pending}
                                        onClick={() => {
                                            readUpTo.mark(chapter.chapter_number);
                                        }}
                                    >
                                        Read up to here
                                        <span className="visually-hidden">, chapter {chapter.chapter_number}</span>
                                    </Button>
                                )}
                            </span>
                        )}
                        {editable && (
                            <TextLink to={`${chapterHref(workId, chapter.chapter_number)}/edit`} tone="muted">
                                Edit <span className="visually-hidden">chapter {chapter.chapter_number}</span>
                            </TextLink>
                        )}
                    </li>
                );
            })}
        </ol>
    );
}
