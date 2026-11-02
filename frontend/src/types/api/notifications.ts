import type { UserResponse } from "./user";

export type NotificationType =
    | "mention"
    | "comment_liked"
    | "content_edited"
    | "fanfic_commented"
    | "fanfic_comment_reply"
    | "fanfic_comment_liked"
    | "chapter_commented"
    | "chapter_comment_reply";

export type AppNotification = {
    id: number;
    type: NotificationType;
    reference_id: string;
    reference_type: string;
    actor: UserResponse;
    message?: string;
    read: boolean;
    created_at: string;
    count: number;
};

export type NotificationList = {
    notifications: AppNotification[];
    total: number;
    limit: number;
    offset: number;
};

export type UnreadCount = {
    count: number;
};
