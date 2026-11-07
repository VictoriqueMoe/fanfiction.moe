import { apiFetch, apiPost, buildQueryString } from "../client";
import type { NotificationList, NotificationShow, UnreadCount } from "../../types/api";

export function listNotifications(show: NotificationShow, offset: number, limit: number): Promise<NotificationList> {
    return apiFetch<NotificationList>(`/notifications${buildQueryString({ show, offset, limit })}`);
}

export function unreadCount(): Promise<UnreadCount> {
    return apiFetch<UnreadCount>("/notifications/unread-count");
}

export function markNotificationRead(id: number): Promise<void> {
    return apiPost<void>(`/notifications/${id}/read`, {});
}

export function markAllNotificationsRead(): Promise<void> {
    return apiPost<void>("/notifications/read", {});
}
