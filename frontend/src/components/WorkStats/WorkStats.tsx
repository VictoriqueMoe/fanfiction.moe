import { chapterProgress, countFormat, formatDate, languageName } from "../../domain/works";
import { useLanguages } from "../../hooks/queries/works";
import type { WorkSummary } from "../../types/api";
import styles from "./WorkStats.module.css";

export type WorkStatsProps = {
    work: WorkSummary;
};

export function WorkStats({ work }: WorkStatsProps) {
    const { languages } = useLanguages();

    const stats: readonly [string, string][] = [
        ["Language", languageName(work.language, languages)],
        ["Words", countFormat.format(work.word_count)],
        ["Chapters", chapterProgress(work)],
        ["Hits", countFormat.format(work.view_count)],
        ["Comments", countFormat.format(work.comment_count)],
        ["Updated", formatDate(work.updated_at)],
    ];

    return (
        <dl className={styles.stats}>
            {stats.map(([label, value]) => (
                <div key={label} className={styles.stat}>
                    <dt>{label}</dt>
                    <dd>{value}</dd>
                </div>
            ))}
        </dl>
    );
}
