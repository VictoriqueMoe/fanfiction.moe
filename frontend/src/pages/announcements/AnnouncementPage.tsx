import { useEffect, useMemo } from "react";
import { useParams } from "react-router";
import { ChapterBody } from "../../components/ChapterBody/ChapterBody";
import { CommentsSection } from "../../components/CommentsSection/CommentsSection";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { PaperSheet } from "../../components/library/PaperSheet/PaperSheet";
import { AnnouncedBy } from "../../components/AnnouncedBy/AnnouncedBy";
import { announcementHtml, wasEdited } from "../../domain/announcements";
import { formatDate } from "../../domain/works";
import { useAnnouncement } from "../../hooks/queries/announcements";
import { useAnnouncementSeen } from "../../hooks/useAnnouncementSeen";
import { usePageTitle } from "../../hooks/usePageTitle";
import { errorStatus } from "../../utils/errorMessage";
import { NotFoundPage } from "../notfound/NotFoundPage";
import styles from "./AnnouncementPage.module.css";

export function AnnouncementPage() {
    const { id = "" } = useParams();
    const { announcement, loading, error } = useAnnouncement(id);
    const { markSeen } = useAnnouncementSeen();
    const html = useMemo(() => announcementHtml(announcement?.body ?? ""), [announcement?.body]);
    usePageTitle(announcement?.title);

    useEffect(() => {
        if (announcement !== null) {
            markSeen(announcement.id);
        }
    }, [announcement, markSeen]);

    if (errorStatus(error) === 404 || errorStatus(error) === 400) {
        return <NotFoundPage />;
    }

    if (announcement === null) {
        return loading ? <p role="status">Loading…</p> : null;
    }

    return (
        <div className={styles.page}>
            <PageTitle
                crumbs={[{ to: "/announcements", label: "Announcements" }]}
                title={announcement.title}
                lede={
                    <>
                        <AnnouncedBy author={announcement.author} />, {formatDate(announcement.created_at)}
                        {wasEdited(announcement) && `, edited ${formatDate(announcement.updated_at)}`}
                    </>
                }
            />
            <div className={styles.columns}>
                <PaperSheet label="The announcement" className={styles.body}>
                    <ChapterBody html={html} />
                </PaperSheet>
                <div id="comments" className={styles.comments}>
                    <CommentsSection target={{ kind: "announcement", id: announcement.id }} blocked={false} />
                </div>
            </div>
        </div>
    );
}
