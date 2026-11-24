import { Banner } from "../../components/Banner/Banner";
import { ChapterBody } from "../../components/ChapterBody/ChapterBody";
import { ReadLimitNotice } from "../../components/ReadLimitNotice/ReadLimitNotice";
import { SimpleText } from "../../components/SimpleText/SimpleText";
import { chapterLabel } from "../../domain/works";
import { useChapter } from "../../hooks/queries/works";
import type { ChapterSummary } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { ChapterEnd } from "./ChapterEnd";
import styles from "./ChapterText.module.css";

export type ChapterTextProps = {
    workId: string;
    chapter: ChapterSummary;
    titled: boolean;
    onEnd?: () => void;
};

export function ChapterText({ workId, chapter, titled, onEnd }: ChapterTextProps) {
    const loaded = useChapter(workId, chapter.chapter_number);

    return (
        <section aria-labelledby={`chapter-${chapter.chapter_number}`} className={styles.chapter}>
            <h2
                id={`chapter-${chapter.chapter_number}`}
                className={titled ? styles.title : "visually-hidden"}
                dir="auto"
            >
                {chapterLabel(chapter)}
            </h2>
            {loaded.error !== null && (
                <ReadLimitNotice error={loaded.error}>
                    <Banner tone="danger">{errorMessage(loaded.error, "This chapter could not be loaded.")}</Banner>
                </ReadLimitNotice>
            )}
            {loaded.loading && <p role="status">Loading chapter…</p>}
            {loaded.chapter !== null && loaded.chapter.notes_before !== "" && (
                <aside className={styles.notes} aria-label="Chapter notes">
                    <p className={styles.notesTitle}>Notes</p>
                    <SimpleText html={loaded.chapter.notes_before} />
                </aside>
            )}
            {loaded.chapter !== null && <ChapterBody html={loaded.chapter.body} />}
            {loaded.chapter !== null && loaded.chapter.notes_after !== "" && (
                <aside className={styles.notes} aria-label="End notes">
                    <p className={styles.notesTitle}>End notes</p>
                    <SimpleText html={loaded.chapter.notes_after} />
                </aside>
            )}
            {loaded.chapter !== null && onEnd !== undefined && <ChapterEnd onReach={onEnd} />}
        </section>
    );
}
