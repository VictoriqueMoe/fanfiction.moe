import { chapterProgress, countFormat, formatDate } from "../../domain/works";
import type { WorkSummary } from "../../types/api";
import styles from "./WorkStats.module.css";

export type WorkStatsProps = {
    work: WorkSummary;
};

export function WorkStats({ work }: WorkStatsProps) {
    const stats: readonly [string, string][] = [
        ["Language", work.language],
        ["Words", countFormat.format(work.words)],
        ["Chapters", chapterProgress(work)],
        ["Kudos", countFormat.format(work.kudos)],
        ["Bookmarks", countFormat.format(work.bookmarks)],
        ["Hits", countFormat.format(work.hits)],
        ["Comments", countFormat.format(work.comments)],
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
