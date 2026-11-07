import { Link } from "react-router";
import { notificationDetail, notificationText } from "../../../domain/notifications";
import { timeAgo } from "../../../domain/works";
import { useMarkNotificationRead } from "../../../hooks/mutations/notifications";
import { useOpenNotification } from "../../../hooks/useOpenNotification";
import type { AppNotification } from "../../../types/api";
import { Button } from "../../Button/Button";
import styles from "./NoteList.module.css";

export type NoteListProps = {
    notifications: readonly AppNotification[];
    now: Date;
};

function NoteRow({ notification, now }: { notification: AppNotification; now: Date }) {
    const { href, open } = useOpenNotification(notification);
    const markRead = useMarkNotificationRead();
    const detail = notificationDetail(notification);

    return (
        <div className={notification.read ? `${styles.row} ${styles.read}` : styles.row}>
            <span aria-hidden="true" className={styles.mark} />
            <div className={styles.body}>
                <Link to={href} onClick={open} className={styles.text}>
                    {notificationText(notification)}
                    {!notification.read && <span className="visually-hidden">, new</span>}
                </Link>
                {detail !== "" && (
                    <span className={styles.detail} dir="auto">
                        {detail}
                    </span>
                )}
            </div>
            <time dateTime={notification.created_at} className={styles.when}>
                {timeAgo(notification.created_at, now)}
            </time>
            {!notification.read && (
                <Button
                    size="small"
                    variant="ghost"
                    className={styles.markRead}
                    disabled={markRead.isPending}
                    onClick={() => {
                        markRead.mutate(notification.id);
                    }}
                >
                    Mark as read
                </Button>
            )}
        </div>
    );
}

export function NoteList({ notifications, now }: NoteListProps) {
    return (
        <ol className={styles.list}>
            {notifications.map(notification => (
                <li key={notification.id}>
                    <NoteRow notification={notification} now={now} />
                </li>
            ))}
        </ol>
    );
}
