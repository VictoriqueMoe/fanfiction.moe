import { notificationDetail, notificationHref, notificationText } from "../domain/notifications";
import type { AppNotification } from "../types/api";
import { reportPlatformError } from "./errorReporter";

const SITE_ICON = "/favicon/android-chrome-192x192.png";

export function isTabHidden(): boolean {
    return document.visibilityState !== "visible" || !document.hasFocus();
}

export function showDesktopNotification(notification: AppNotification): void {
    if (!("Notification" in window) || window.Notification.permission !== "granted") {
        return;
    }

    if (!isTabHidden()) {
        return;
    }

    const href = notificationHref(notification);
    const popup = new window.Notification(notificationText(notification), {
        body: notificationDetail(notification),
        icon: notification.actor.avatar_url || SITE_ICON,
        tag: `notification-${notification.id}-${notification.count}`,
    });

    popup.onclick = () => {
        window.focus();
        window.location.href = href;
        popup.close();
    };
}

export function askNotificationPermission(): void {
    if (!("Notification" in window) || window.Notification.permission !== "default") {
        return;
    }

    window.Notification.requestPermission().catch((error: unknown) => {
        reportPlatformError(error, "notifications");
    });
}
