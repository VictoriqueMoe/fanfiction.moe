import { Link, useNavigate } from "react-router";
import { notificationHref, notificationText } from "../../../domain/notifications";
import { timeAgo } from "../../../domain/works";
import { useMarkNotificationRead } from "../../../hooks/mutations/notifications";
import type { AppNotification } from "../../../types/api";
import { Tape } from "../Tape/Tape";
import styles from "./NotePin.module.css";

export type NotePinProps = {
    notification: AppNotification;
    now: Date;
};

export function NotePin({ notification, now }: NotePinProps) {
    const navigate = useNavigate();
    const markRead = useMarkNotificationRead();
    const href = notificationHref(notification);

    return (
        <Link
            to={href}
            className={notification.read ? `${styles.note} ${styles.read}` : styles.note}
            onClick={event => {
                if (notification.read) {
                    return;
                }

                event.preventDefault();
                markRead.mutate(notification.id, {
                    onSettled: () => {
                        navigate(href);
                    },
                });
            }}
        >
            <Tape />
            {!notification.read && <span className={styles.new}>new</span>}
            <span className={styles.text}>{notificationText(notification)}</span>
            {notification.message !== undefined && notification.message !== "" && (
                <span className={styles.message} dir="auto">
                    {notification.message}
                </span>
            )}
            <time dateTime={notification.created_at} className={styles.when}>
                {timeAgo(notification.created_at, now)}
            </time>
        </Link>
    );
}
