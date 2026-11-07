import type { MouseEvent } from "react";
import { useNavigate } from "react-router";
import { notificationHref } from "../domain/notifications";
import type { AppNotification } from "../types/api";
import { useMarkNotificationRead } from "./mutations/notifications";

export function useOpenNotification(notification: AppNotification) {
    const navigate = useNavigate();
    const markRead = useMarkNotificationRead();
    const href = notificationHref(notification);

    return {
        href,
        open: (event: MouseEvent<HTMLAnchorElement>) => {
            if (notification.read) {
                return;
            }

            event.preventDefault();
            markRead.mutate(notification.id, {
                onSettled: () => {
                    navigate(href);
                },
            });
        },
    };
}
