import { Link, useNavigate, useSearchParams } from "react-router";
import { Banner } from "../../components/Banner/Banner";
import { Button } from "../../components/Button/Button";
import { Pagination } from "../../components/Pagination/Pagination";
import { pageFrom } from "../../domain/filters";
import { notificationHref, notificationText } from "../../domain/notifications";
import { formatDate } from "../../domain/works";
import { useMarkAllNotificationsRead, useMarkNotificationRead } from "../../hooks/mutations/notifications";
import { NOTIFICATIONS_PAGE_SIZE, useNotifications, useUnreadCount } from "../../hooks/queries/notifications";
import { errorMessage } from "../../utils/errorMessage";
import styles from "./NotificationsPage.module.css";

export function NotificationsPage() {
    const [searchParams] = useSearchParams();
    const navigate = useNavigate();
    const page = pageFrom(searchParams);
    const { list, loading, error } = useNotifications((page - 1) * NOTIFICATIONS_PAGE_SIZE, true);
    const { count } = useUnreadCount(true);
    const markRead = useMarkNotificationRead();
    const markAll = useMarkAllNotificationsRead();
    const notifications = list?.notifications ?? [];
    const pageCount = Math.max(1, Math.ceil((list?.total ?? 0) / NOTIFICATIONS_PAGE_SIZE));

    return (
        <div className={styles.page}>
            <header className={styles.header}>
                <h1>Notifications</h1>
                <Button size="small" disabled={count === 0 || markAll.isPending} onClick={() => markAll.mutate()}>
                    Mark all as read
                </Button>
            </header>

            {error !== null && (
                <Banner tone="danger">{errorMessage(error, "Notifications could not be loaded.")}</Banner>
            )}
            {loading && <p role="status">Loading…</p>}
            {!loading && error === null && notifications.length === 0 && (
                <p className={styles.empty}>Nothing yet. Comments, replies and mentions will show up here.</p>
            )}

            {notifications.length > 0 && (
                <ol className={styles.list}>
                    {notifications.map(notification => (
                        <li
                            key={notification.id}
                            className={notification.read ? styles.item : `${styles.item} ${styles.unread}`}
                        >
                            <Link
                                to={notificationHref(notification)}
                                className={styles.link}
                                onClick={event => {
                                    if (notification.read) {
                                        return;
                                    }

                                    event.preventDefault();
                                    markRead.mutate(notification.id, {
                                        onSettled: () => {
                                            navigate(notificationHref(notification));
                                        },
                                    });
                                }}
                            >
                                {notificationText(notification)}
                            </Link>
                            {notification.message !== undefined && notification.message !== "" && (
                                <p className={styles.message} dir="auto">
                                    {notification.message}
                                </p>
                            )}
                            <p className={styles.meta}>
                                {notification.read ? "" : "New · "}
                                <time dateTime={notification.created_at}>{formatDate(notification.created_at)}</time>
                            </p>
                        </li>
                    ))}
                </ol>
            )}

            {pageCount > 1 && (
                <Pagination
                    label="Notification pages"
                    page={page}
                    pageCount={pageCount}
                    hrefFor={target => (target === 1 ? "/notifications" : `/notifications?page=${target}`)}
                />
            )}
        </div>
    );
}
