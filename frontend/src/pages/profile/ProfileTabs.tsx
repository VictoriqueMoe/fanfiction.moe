import { useState } from "react";
import { Link } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { CardShelf } from "../../components/library/CardShelf/CardShelf";
import { IndexCard } from "../../components/library/IndexCard/IndexCard";
import { UniverseShelf } from "../../components/library/UniverseShelf/UniverseShelf";
import { ViewList } from "../../components/library/ViewList/ViewList";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { ReadLimitNotice } from "../../components/ReadLimitNotice/ReadLimitNotice";
import { ReportButton } from "../../components/ReportButton/ReportButton";
import { SimpleText } from "../../components/SimpleText/SimpleText";
import { authorName, countedWithHidden } from "../../domain/works";
import { useUserUniverses } from "../../hooks/queries/profile";
import { useBookmarks, useUserSeries } from "../../hooks/queries/shelf";
import { useAuthorWorks } from "../../hooks/queries/works";
import { useMemberProfile } from "../../hooks/useMemberProfile";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import { type TableSortOption, useTableSort } from "../../hooks/useTableSort";
import { useTableView } from "../../hooks/useTableView";
import type { AuthorSort } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import { ArrangedStories } from "./ArrangedStories";
import styles from "./ProfilePage.module.css";

const PROFILE_SORTS: readonly TableSortOption<AuthorSort>[] = [
    { value: "profile", label: "Writer's order" },
    { value: "updated", label: "Last updated" },
];

export function ProfileStories() {
    const { profile, username, isSelf } = useMemberProfile();
    const table = usePagedList();
    const sort = useTableSort("profile-stories", table, PROFILE_SORTS);
    const view = useTableView();
    const { list, loading, placeholder, error } = useAuthorWorks(username, {
        ...table.query,
        sort: sort.value,
        direction: sort.direction,
    });
    const [now] = useState(() => new Date());
    usePageTitle(profile === null ? undefined : `${authorName(profile)}: Stories`);

    if (profile === null) {
        return null;
    }

    const works = list?.fanfics ?? [];
    const total = list?.total ?? 0;
    const inOrder = sort.value === "profile" && sort.direction === "desc" && table.search === "";
    const arranging = isSelf && inOrder && !placeholder && error === null;

    return (
        <section aria-label="Stories" className={styles.section}>
            {error !== null && (
                <ReadLimitNotice error={error}>
                    <Banner tone="danger">{errorMessage(error, "The stories could not be loaded.")}</Banner>
                </ReadLimitNotice>
            )}
            {loading && <p role="status">Loading stories…</p>}
            {isSelf && !inOrder && total > 1 && (
                <p className={styles.quiet}>
                    To arrange your stories, show them in Writer&apos;s order, descending, with the search box empty.
                </p>
            )}
            <PaginatedTable
                label="Stories"
                table={table}
                total={list?.total ?? null}
                hidden={list?.hidden_count}
                view={view}
                sort={sort}
                searchLabel="Search these stories"
                empty={
                    isSelf ? "You have not posted a story yet." : `${authorName(profile)} has not posted a story yet.`
                }
            >
                {arranging ? (
                    <ArrangedStories
                        works={works}
                        offset={table.query.offset}
                        total={total}
                        view={view.mode}
                        now={now}
                    />
                ) : (
                    <CardShelf works={works} now={now} view={view.mode} />
                )}
            </PaginatedTable>
        </section>
    );
}

export function ProfileSeries() {
    const { profile, username, isSelf } = useMemberProfile();
    const table = usePagedList();
    const view = useTableView();
    const { list, loading, error } = useUserSeries(username, table.query);
    usePageTitle(profile === null ? undefined : `${authorName(profile)}: Series`);

    if (profile === null) {
        return null;
    }

    return (
        <section aria-label="Series" className={styles.section}>
            {error !== null && <Banner tone="danger">{errorMessage(error, "The series could not be loaded.")}</Banner>}
            {loading && <p role="status">Loading series…</p>}
            <PaginatedTable
                label="Series"
                table={table}
                total={list?.total ?? null}
                view={view}
                searchLabel="Search these series"
                empty={isSelf ? "You have not started a series yet." : `${authorName(profile)} has no series yet.`}
            >
                <ViewList view={view.mode} cardsClassName={styles.seriesList}>
                    {(list?.series ?? []).map(entry => (
                        <li key={entry.id} className={styles.seriesCard}>
                            {entry.cover_image_url !== undefined && (
                                <img src={entry.cover_image_url} alt="" loading="lazy" className={styles.seriesCover} />
                            )}
                            <Link to={`/series/${entry.id}`} className={styles.seriesTitle} dir="auto">
                                {entry.title}
                            </Link>
                            {entry.summary !== "" && (
                                <SimpleText html={entry.summary} className={styles.seriesSummary} />
                            )}
                            <p className={styles.quiet}>
                                {countedWithHidden(entry.story_count, entry.hidden_count, "part", "parts")}
                                {entry.is_complete ? ", complete" : ", still growing"}
                            </p>
                        </li>
                    ))}
                </ViewList>
            </PaginatedTable>
        </section>
    );
}

export function ProfileBookmarks() {
    const { profile, username, isSelf, viewerId } = useMemberProfile();
    const table = usePagedList();
    const view = useTableView();
    const { bookmarks, loading, error } = useBookmarks(username, table.query);
    const [now] = useState(() => new Date());
    usePageTitle(profile === null ? undefined : `${authorName(profile)}: Bookmarks`);

    if (profile === null) {
        return null;
    }

    return (
        <section aria-label="Bookmarks" className={styles.section}>
            {error !== null && (
                <ReadLimitNotice error={error}>
                    <Banner tone="danger">{errorMessage(error, "The bookmarks could not be loaded.")}</Banner>
                </ReadLimitNotice>
            )}
            {loading && <p role="status">Loading bookmarks…</p>}
            <PaginatedTable
                label="Bookmarks"
                table={table}
                total={bookmarks?.total ?? null}
                hidden={bookmarks?.hidden_count}
                view={view}
                searchLabel="Search these bookmarks"
                empty={
                    isSelf
                        ? "No bookmarks yet. Bookmark a story from its page to keep it here."
                        : `${authorName(profile)} has no public bookmarks.`
                }
            >
                <ViewList view={view.mode} cardsClassName={styles.bookmarks}>
                    {(bookmarks?.bookmarks ?? []).map(item => (
                        <li key={item.fanfic.id} className={styles.bookmark}>
                            <IndexCard work={item.fanfic} now={now} />
                            {(item.bookmark.is_rec ||
                                item.bookmark.notes !== "" ||
                                (isSelf && item.bookmark.is_private)) && (
                                <div className={styles.slip}>
                                    {item.bookmark.is_rec && <span className={styles.rec}>Recommended</span>}
                                    {isSelf && item.bookmark.is_private && (
                                        <span className={styles.quiet}>Only you see this</span>
                                    )}
                                    {item.bookmark.notes !== "" && <SimpleText html={item.bookmark.notes} />}
                                    {viewerId !== null && !isSelf && item.bookmark.notes !== "" && (
                                        <ReportButton
                                            target={{ type: "bookmark", id: item.fanfic.id, contextId: profile.id }}
                                            what="bookmark note"
                                        />
                                    )}
                                </div>
                            )}
                        </li>
                    ))}
                </ViewList>
            </PaginatedTable>
        </section>
    );
}

export function ProfileUniverses() {
    const { profile, username, isSelf } = useMemberProfile();
    const table = usePagedList();
    const view = useTableView();
    const { universes, loading, error } = useUserUniverses(username, table.query);
    usePageTitle(profile === null ? undefined : `${authorName(profile)}: Universes`);

    if (profile === null) {
        return null;
    }

    return (
        <section aria-label="Universes" className={styles.section}>
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "The universes could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading universes…</p>}
            <PaginatedTable
                label="Universes"
                table={table}
                total={universes?.total ?? null}
                view={view}
                searchLabel="Search these universes"
                empty={
                    isSelf
                        ? "You have not started a universe yet."
                        : `${authorName(profile)} has not built a universe yet.`
                }
            >
                <UniverseShelf universes={universes?.universes ?? []} showOwner={false} view={view.mode} />
            </PaginatedTable>
        </section>
    );
}
