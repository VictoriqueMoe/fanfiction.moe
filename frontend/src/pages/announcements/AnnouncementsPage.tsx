import { useEffect } from "react";
import { Link } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { PaginatedTable } from "../../components/PaginatedTable/PaginatedTable";
import { AnnouncedBy } from "../../components/AnnouncedBy/AnnouncedBy";
import { announcementHref } from "../../domain/announcements";
import { counted, formatDate } from "../../domain/works";
import { useAnnouncements, useLatestAnnouncement } from "../../hooks/queries/announcements";
import { useAnnouncementSeen } from "../../hooks/useAnnouncementSeen";
import { usePagedList } from "../../hooks/usePagedList";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./AnnouncementsPage.module.css";

export function AnnouncementsPage() {
    usePageTitle("Announcements");
    const table = usePagedList();
    const { announcements, loading, error } = useAnnouncements(table.query);
    const { announcement: latest } = useLatestAnnouncement();
    const { markSeen } = useAnnouncementSeen();
    const list = announcements?.announcements ?? [];

    useEffect(() => {
        if (latest !== null) {
            markSeen(latest.id);
        }
    }, [latest, markSeen]);

    return (
        <div className={styles.page}>
            <PageTitle
                title="Announcements"
                lede="News about the site from the people who run it. Pinned announcements stay at the top."
            />
            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "The announcements could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading…</p>}
            <PaginatedTable
                label="Announcements"
                table={table}
                total={announcements?.total ?? null}
                empty="Nothing has been announced yet."
            >
                <ol className={styles.list}>
                    {list.map(announcement => (
                        <li key={announcement.id}>
                            <article
                                aria-labelledby={`announcement-${announcement.id}`}
                                className={announcement.pinned ? `${styles.entry} ${styles.pinned}` : styles.entry}
                            >
                                <div className={styles.head}>
                                    <h2 id={`announcement-${announcement.id}`} className={styles.title} dir="auto">
                                        <Link to={announcementHref(announcement.id)}>{announcement.title}</Link>
                                    </h2>
                                    {announcement.pinned && <span className={styles.pin}>Pinned</span>}
                                </div>
                                <p className={styles.meta}>
                                    <AnnouncedBy author={announcement.author} />,{" "}
                                    <time dateTime={announcement.created_at}>
                                        {formatDate(announcement.created_at)}
                                    </time>
                                    {", "}
                                    {counted(announcement.comment_count, "comment", "comments")}
                                </p>
                                <p className={styles.excerpt} dir="auto">
                                    {announcement.excerpt}
                                </p>
                            </article>
                        </li>
                    ))}
                </ol>
            </PaginatedTable>
        </div>
    );
}
