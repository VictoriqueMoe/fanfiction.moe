import { notificationHref } from "../domain/notifications";
import type { AppNotification } from "../types/api";
import { useMarkNotificationRead } from "./mutations/notifications";

export function useOpenNotification(notification: AppNotification) {
    const markRead = useMarkNotificationRead();

    return {
        href: notificationHref(notification),
        open: () => {
            if (!notification.read) {
                markRead.mutate(notification.id);
            }
        },
    };
}
