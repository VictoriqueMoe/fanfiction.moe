import { useNavigate } from "react-router";
import { chapterHref, chapterLabel } from "../../domain/works";
import type { ChapterSummary } from "../../types/api";
import { ButtonLink } from "../Button/ButtonLink";
import { SelectField } from "../FormField/controls";
import styles from "./ChapterNav.module.css";

export type ChapterNavProps = {
    workId: string;
    chapters: readonly ChapterSummary[];
    current: number;
};

export function ChapterNav({ workId, chapters, current }: ChapterNavProps) {
    const navigate = useNavigate();

    if (chapters.length <= 1) {
        return null;
    }

    const previous = chapters.find(chapter => chapter.chapter_number === current - 1);
    const next = chapters.find(chapter => chapter.chapter_number === current + 1);

    return (
        <nav aria-label="Chapters" className={styles.nav}>
            {previous ? (
                <ButtonLink to={chapterHref(workId, previous.chapter_number)} size="small">
                    Previous chapter
                </ButtonLink>
            ) : (
                <span />
            )}
            <div className={styles.jump}>
                <SelectField
                    label="Chapter"
                    value={String(current)}
                    options={chapters.map(chapter => ({
                        value: String(chapter.chapter_number),
                        label: chapterLabel(chapter),
                    }))}
                    onChange={event => {
                        navigate(chapterHref(workId, Number(event.target.value)));
                    }}
                />
            </div>
            {next ? (
                <ButtonLink to={chapterHref(workId, next.chapter_number)} size="small" variant="primary">
                    Next chapter
                </ButtonLink>
            ) : (
                <span />
            )}
        </nav>
    );
}
