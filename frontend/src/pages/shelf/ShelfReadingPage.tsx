import { useState } from "react";
import { useMatch } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { ButtonLink } from "../../components/Button/ButtonLink";
import { IndexCard } from "../../components/library/IndexCard/IndexCard";
import { ViewList } from "../../components/library/ViewList/ViewList";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { chapterHref, chapterToRead } from "../../domain/works";
import { useReadingShelf } from "../../hooks/queries/works";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import { useTableView } from "../../hooks/useTableView";
import type { ReadingShelf } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./Shelf.module.css";

type Shelf = {
    title: string;
    search: string;
    empty: string;
};

const SHELVES: Readonly<Record<ReadingShelf, Shelf>> = {
    "in-progress": {
        title: "In progress",
        search: "Search the stories you are reading",
        empty: "Nothing in progress. A story you start reading waits here until you have read every chapter.",
    },
    finished: {
        title: "Finished",
        search: "Search the stories you have finished",
        empty: "Nothing finished yet. A story moves here once you have read every chapter, and back to In progress if a new chapter is posted.",
    },
};

export function ShelfReadingPage() {
    const shelf: ReadingShelf = useMatch("/shelf/finished") === null ? "in-progress" : "finished";
    const chosen = SHELVES[shelf];
    usePageTitle(`Your shelf: ${chosen.title}`);
    const table = usePagedList();
    const view = useTableView();
    const { list, loading, error } = useReadingShelf(shelf, table.query);
    const [now] = useState(() => new Date());
    const works = list?.fanfics ?? [];

    return (
        <section aria-label={chosen.title} className={styles.section}>
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "Your reading could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading your reading…</p>}
            <PaginatedTable
                label={chosen.title}
                table={table}
                total={list?.total ?? null}
                hidden={list?.hidden_count}
                view={view}
                searchLabel={chosen.search}
                empty={chosen.empty}
            >
                <ViewList view={view.mode} cardsClassName={styles.bookmarks}>
                    {works.map(work => {
                        const next =
                            work.viewer_reading === undefined
                                ? 1
                                : chapterToRead(work.viewer_reading, work.chapter_count);

                        return (
                            <li key={work.id} className={styles.bookmark}>
                                <IndexCard work={work} now={now} />
                                {shelf === "in-progress" && (
                                    <div className={styles.slip}>
                                        <ButtonLink to={chapterHref(work.id, next)} size="small">
                                            Carry on from chapter {next}
                                            <span className="visually-hidden"> of {work.title}</span>
                                        </ButtonLink>
                                    </div>
                                )}
                            </li>
                        );
                    })}
                </ViewList>
            </PaginatedTable>
        </section>
    );
}
