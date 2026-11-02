import { Link } from "react-router";
import { notificationHref, notificationText } from "../../../domain/notifications";
import { timeAgo } from "../../../domain/works";
import type { AppNotification } from "../../../types/api";
import { Tape } from "../Tape/Tape";
import styles from "./NotePin.module.css";

export type NotePinProps = {
    notification: AppNotification;
    now: Date;
};

export function NotePin({ notification, now }: NotePinProps) {
    return (
        <Link to={notificationHref(notification)} className={styles.note}>
            <Tape />
            <span className={styles.text}>{notificationText(notification)}</span>
            <span className={styles.when}>{timeAgo(notification.created_at, now)}</span>
        </Link>
    );
}
