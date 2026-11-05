import { useState } from "react";
import { useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { NotePin } from "../../components/library/NotePin/NotePin";
import { PageTitle } from "../../components/library/PageTitle/PageTitle";
import { Pagination } from "../../components/Pagination/Pagination";
import { pageFrom } from "../../domain/filters";
import { counted } from "../../domain/works";
import { useMarkAllNotificationsRead } from "../../hooks/mutations/notifications";
import { NOTIFICATIONS_PAGE_SIZE, useNotifications, useUnreadCount } from "../../hooks/queries/notifications";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./NotificationsPage.module.css";

export function NotificationsPage() {
    const [searchParams] = useSearchParams();
    const page = pageFrom(searchParams);
    const { list, loading, error } = useNotifications((page - 1) * NOTIFICATIONS_PAGE_SIZE, true);
    const { count } = useUnreadCount(true);
    const markAll = useMarkAllNotificationsRead();
    const notifications = list?.notifications ?? [];
    const pageCount = Math.max(1, Math.ceil((list?.total ?? 0) / NOTIFICATIONS_PAGE_SIZE));
    const [now] = useState(() => new Date());

    return (
        <div className={styles.page}>
            <PageTitle
                title="Notes for you"
                lede={count === 0 ? "You have read every note." : `${counted(count, "new note", "new notes")}.`}
                actions={
                    <Button disabled={count === 0 || markAll.isPending} onClick={() => markAll.mutate()}>
                        Mark all as read
                    </Button>
                }
            />

            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "Notifications could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading…</p>}
            {!loading && error === null && notifications.length === 0 && (
                <p className={styles.empty}>Nothing pinned up yet. Comments, replies and mentions will show up here.</p>
            )}

            {notifications.length > 0 && (
                <ol className={styles.board}>
                    {notifications.map(notification => (
                        <li key={notification.id}>
                            <NotePin notification={notification} now={now} />
                        </li>
                    ))}
                </ol>
            )}

            <Pagination
                label="Notification pages"
                page={page}
                pageCount={pageCount}
                hrefFor={target => (target === 1 ? "/notifications" : `/notifications?page=${target}`)}
            />
        </div>
    );
}
