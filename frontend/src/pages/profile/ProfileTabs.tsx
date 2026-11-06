import { useState } from "react";
import { Link, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { CardShelf } from "../../components/library/CardShelf/CardShelf";
import { IndexCard } from "../../components/library/IndexCard/IndexCard";
import { UniverseShelf } from "../../components/library/UniverseShelf/UniverseShelf";
import { Pagination } from "../../components/Pagination/Pagination";
import { ReportButton } from "../../components/ReportButton/ReportButton";
import { pageFrom } from "../../domain/filters";
import { profileHref } from "../../domain/profile";
import { authorName, counted } from "../../domain/works";
import { PROFILE_UNIVERSES_PAGE_SIZE, useUserUniverses } from "../../hooks/queries/profile";
import { BOOKMARKS_PAGE_SIZE, useBookmarks, useUserSeries } from "../../hooks/queries/shelf";
import { AUTHOR_WORKS_PAGE_SIZE, useAuthorWorks } from "../../hooks/queries/works";
import { useMemberProfile } from "../../hooks/useMemberProfile";
import type { ProfileTab } from "../../types/api";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./ProfilePage.module.css";

function pagedHref(username: string, tab: ProfileTab): (page: number) => string {
    return page => (page === 1 ? profileHref(username, tab) : `${profileHref(username, tab)}?page=${page}`);
}

function pageCount(total: number | undefined, size: number): number {
    return Math.max(1, Math.ceil((total ?? 0) / size));
}

export function ProfileStories() {
    const { profile, username, isSelf } = useMemberProfile();
    const [params] = useSearchParams();
    const page = pageFrom(params);
    const { list, loading, error } = useAuthorWorks(username, (page - 1) * AUTHOR_WORKS_PAGE_SIZE);
    const [now] = useState(() => new Date());

    if (profile === null) {
        return null;
    }

    const works = list?.fanfics ?? [];

    return (
        <section aria-label="Stories" className={styles.section}>
            {error !== null && <Banner tone="danger">{errorMessage(error, "The stories could not be loaded.")}</Banner>}
            {loading && <p role="status">Loading stories…</p>}
            {list !== null && works.length === 0 && (
                <p className={styles.empty}>
                    {isSelf ? "You have not posted a story yet." : `${authorName(profile)} has not posted a story yet.`}
                </p>
            )}
            <CardShelf works={works} now={now} />
            <Pagination
                label="Pages of stories"
                page={page}
                pageCount={pageCount(list?.total, AUTHOR_WORKS_PAGE_SIZE)}
                hrefFor={pagedHref(profile.username, "stories")}
            />
        </section>
    );
}

export function ProfileSeries() {
    const { profile, username, isSelf } = useMemberProfile();
    const { series, loading, error } = useUserSeries(username);

    if (profile === null) {
        return null;
    }

    return (
        <section aria-label="Series" className={styles.section}>
            {error !== null && <Banner tone="danger">{errorMessage(error, "The series could not be loaded.")}</Banner>}
            {loading && <p role="status">Loading series…</p>}
            {!loading && series.length === 0 && (
                <p className={styles.empty}>
                    {isSelf ? "You have not started a series yet." : `${authorName(profile)} has no series yet.`}
                </p>
            )}
            {series.length > 0 && (
                <ol className={styles.seriesList}>
                    {series.map(entry => (
                        <li key={entry.id} className={styles.seriesCard}>
                            <Link to={`/series/${entry.id}`} className={styles.seriesTitle} dir="auto">
                                {entry.title}
                            </Link>
                            {entry.summary !== "" && (
                                <p dir="auto" className={styles.seriesSummary}>
                                    {entry.summary}
                                </p>
                            )}
                            <p className={styles.quiet}>
                                {counted(entry.story_count, "part", "parts")}
                                {entry.is_complete ? ", complete" : ", still growing"}
                            </p>
                        </li>
                    ))}
                </ol>
            )}
        </section>
    );
}

export function ProfileBookmarks() {
    const { profile, username, isSelf, viewerId } = useMemberProfile();
    const [params] = useSearchParams();
    const page = pageFrom(params);
    const { bookmarks, loading, error } = useBookmarks(username, (page - 1) * BOOKMARKS_PAGE_SIZE);
    const [now] = useState(() => new Date());

    if (profile === null) {
        return null;
    }

    const items = bookmarks?.bookmarks ?? [];

    return (
        <section aria-label="Bookmarks" className={styles.section}>
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "The bookmarks could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading bookmarks…</p>}
            {bookmarks !== null && items.length === 0 && (
                <p className={styles.empty}>
                    {isSelf
                        ? "No bookmarks yet. Bookmark a story from its page to keep it here."
                        : `${authorName(profile)} has no public bookmarks.`}
                </p>
            )}
            {items.length > 0 && (
                <ol className={styles.bookmarks}>
                    {items.map(item => (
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
                                    {item.bookmark.notes !== "" && <p dir="auto">{item.bookmark.notes}</p>}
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
                </ol>
            )}
            <Pagination
                label="Pages of bookmarks"
                page={page}
                pageCount={pageCount(bookmarks?.total, BOOKMARKS_PAGE_SIZE)}
                hrefFor={pagedHref(profile.username, "bookmarks")}
            />
        </section>
    );
}

export function ProfileUniverses() {
    const { profile, username, isSelf } = useMemberProfile();
    const [params] = useSearchParams();
    const page = pageFrom(params);
    const { universes, loading, error } = useUserUniverses(username, (page - 1) * PROFILE_UNIVERSES_PAGE_SIZE);

    if (profile === null) {
        return null;
    }

    const list = universes?.universes ?? [];

    return (
        <section aria-label="Universes" className={styles.section}>
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "The universes could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading universes…</p>}
            {universes !== null && list.length === 0 && (
                <p className={styles.empty}>
                    {isSelf
                        ? "You have not started a universe yet."
                        : `${authorName(profile)} has not built a universe yet.`}
                </p>
            )}
            <UniverseShelf universes={list} showOwner={false} />
            <Pagination
                label="Pages of universes"
                page={page}
                pageCount={pageCount(universes?.total, PROFILE_UNIVERSES_PAGE_SIZE)}
                hrefFor={pagedHref(profile.username, "universes")}
            />
        </section>
    );
}
