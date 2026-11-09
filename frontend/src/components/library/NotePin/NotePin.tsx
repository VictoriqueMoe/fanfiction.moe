import { Link } from "react-router";
import { notificationDetail, notificationText } from "../../../domain/notifications";
import { timeAgo } from "../../../domain/works";
import { useOpenNotification } from "../../../hooks/useOpenNotification";
import type { AppNotification } from "../../../types/api";
import { Tape } from "../Tape/Tape";
import styles from "./NotePin.module.css";

export type NotePinProps = {
    notification: AppNotification;
    now: Date;
};

export function NotePin({ notification, now }: NotePinProps) {
    const { href, open } = useOpenNotification(notification);
    const detail = notificationDetail(notification);

    return (
        <Link to={href} className={notification.read ? `${styles.note} ${styles.read}` : styles.note} onClick={open}>
            <Tape />
            {!notification.read && <span className={styles.new}>new</span>}
            <span className={styles.text}>{notificationText(notification)}</span>
            {detail !== "" && (
                <span className={styles.message} dir="auto">
                    {detail}
                </span>
            )}
            <time dateTime={notification.created_at} className={styles.when}>
                {timeAgo(notification.created_at, now)}
            </time>
        </Link>
    );
}
