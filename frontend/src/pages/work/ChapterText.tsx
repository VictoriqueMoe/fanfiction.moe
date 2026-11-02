import { Banner } from "../../components/Banner/Banner";
import { ChapterBody } from "../../components/ChapterBody/ChapterBody";
import { ReadLimitNotice } from "../../components/ReadLimitNotice/ReadLimitNotice";
import { chapterLabel } from "../../domain/works";
import { useChapter } from "../../hooks/queries/works";
import type { ChapterSummary } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./ChapterText.module.css";

export type ChapterTextProps = {
    workId: string;
    chapter: ChapterSummary;
    titled: boolean;
};

export function ChapterText({ workId, chapter, titled }: ChapterTextProps) {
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
            {loaded.chapter !== null && <ChapterBody html={loaded.chapter.body} />}
        </section>
    );
}
