import { Link } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { ReadLimitNotice } from "../../components/ReadLimitNotice/ReadLimitNotice";
import { lengthLine, storyHref } from "../../domain/works";
import { useAddSeriesStory } from "../../hooks/mutations/shelf";
import { useAuthorWorks } from "../../hooks/queries/works";
import { usePagedList } from "../../hooks/usePagedList";
import type { Series } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./SeriesPage.module.css";

export type AddStoriesSheetProps = {
    series: Series;
};

export function AddStoriesSheet({ series }: AddStoriesSheetProps) {
    const table = usePagedList();
    const { list, loading, error } = useAuthorWorks(series.author.username, {
        ...table.query,
        sort: "updated",
        direction: "desc",
    });
    const add = useAddSeriesStory();
    const inSeries = new Set((series.stories ?? []).map(story => story.id));
    const stories = list?.fanfics ?? [];

    return (
        <PaperSheet labelledBy="add-stories-title">
            <h2 id="add-stories-title" className={styles.sheetTitle}>
                Add your stories
            </h2>
            <p className={styles.note}>Each story goes in as the newest part. Reorder parts with Earlier and Later.</p>
            {(error ?? add.error) !== null && (
                <ReadLimitNotice error={error ?? add.error}>
                    <Banner tone="danger">{errorMessage(error ?? add.error, "The story could not be added.")}</Banner>
                </ReadLimitNotice>
            )}
            {loading && <p role="status">Loading…</p>}
            <PaginatedTable
                label="Your stories"
                table={table}
                total={list?.total ?? null}
                searchLabel="Search your stories"
                empty="You have not written any stories yet."
            >
                <ul className={styles.picks}>
                    {stories.map(story => (
                        <li key={story.id} className={styles.pick}>
                            <Link to={storyHref(story.id)} dir="auto">
                                {story.title}
                            </Link>
                            <span className={styles.reach}>
                                {story.status === "draft" ? "Draft, " : ""}
                                {lengthLine(story)}
                            </span>
                            {inSeries.has(story.id) ? (
                                <span className={styles.reach}>In this series</span>
                            ) : (
                                <Button
                                    size="small"
                                    disabled={add.isPending}
                                    aria-label={`Add ${story.title} to the series`}
                                    onClick={() => {
                                        add.mutate({ seriesId: series.id, workId: story.id });
                                    }}
                                >
                                    Add
                                </Button>
                            )}
                        </li>
                    ))}
                </ul>
            </PaginatedTable>
        </PaperSheet>
    );
}
