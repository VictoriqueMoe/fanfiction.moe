import { Link } from "react-router";
import { announcedBy, announcementHref } from "../../../domain/announcements";
import { formatDate } from "../../../domain/works";
import type { Announcement } from "../../../types/api";
import { Button } from "../../Button/Button";
import { TapedNote } from "../TapedNote/TapedNote";
import styles from "./AnnouncementNote.module.css";

export type AnnouncementNoteProps = {
    announcement: Announcement;
    onDismiss: (id: string) => void;
};

export function AnnouncementNote({ announcement, onDismiss }: AnnouncementNoteProps) {
    return (
        <TapedNote tone="butter" className={styles.note}>
            <section aria-labelledby="announcement-note-title" className={styles.body}>
                <p className={styles.label}>{announcement.pinned ? "Pinned announcement" : "New announcement"}</p>
                <h2 id="announcement-note-title" className={styles.title} dir="auto">
                    <Link to={announcementHref(announcement.id)}>{announcement.title}</Link>
                </h2>
                <p className={styles.excerpt} dir="auto">
                    {announcement.excerpt}
                </p>
                <div className={styles.foot}>
                    <span className={styles.meta}>
                        {announcedBy(announcement)}, {formatDate(announcement.created_at)}
                    </span>
                    <Button
                        size="small"
                        variant="ghost"
                        onClick={() => {
                            onDismiss(announcement.id);
                        }}
                    >
                        Dismiss
                    </Button>
                </div>
            </section>
        </TapedNote>
    );
}
