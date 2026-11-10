import type { UserResponse } from "./user";

export type NotificationType =
    | "mention"
    | "comment_liked"
    | "content_edited"
    | "fanfic_commented"
    | "fanfic_comment_reply"
    | "fanfic_comment_liked"
    | "chapter_commented"
    | "chapter_comment_reply"
    | "story_updated"
    | "author_posted"
    | "series_updated"
    | "fandom_story"
    | "universe_story"
    | "universe_lore"
    | "universe_character"
    | "character_story"
    | "pairing_story"
    | "universe_commented"
    | "universe_comment_reply"
    | "lore_commented"
    | "lore_comment_reply"
    | "character_commented"
    | "character_comment_reply"
    | "announcement_commented"
    | "announcement_comment_reply"
    | "story_inspired"
    | "chat_message"
    | "story_refiled"
    | "character_removed"
    | "report"
    | "report_resolved"
    | "suggestion_made"
    | "suggestion_done"
    | "suggestion_commented"
    | "suggestion_comment_reply"
    | "characters_ready";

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

export type NotificationShow = "unread" | "all";

export type NotificationList = {
    notifications: AppNotification[];
    total: number;
    limit: number;
    offset: number;
};

export type UnreadCount = {
    count: number;
};
