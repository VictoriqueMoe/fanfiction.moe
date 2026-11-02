import type { AppNotification, NotificationType } from "../types/api";
import { storyHref } from "./works";

const VERBS: Readonly<Record<NotificationType, string>> = {
    mention: "mentioned you",
    comment_liked: "liked your comment",
    content_edited: "edited your comment",
    fanfic_commented: "commented on your story",
    fanfic_comment_reply: "replied to your comment",
    fanfic_comment_liked: "liked your comment",
};

export function notificationText(notification: Pick<AppNotification, "type" | "actor" | "count">): string {
    const actor = notification.actor.display_name || notification.actor.username;
    const others = notification.count > 1 ? ` and ${notification.count - 1} more` : "";

    return `${actor}${others} ${VERBS[notification.type]}`;
}

export function notificationHref(notification: Pick<AppNotification, "reference_id" | "reference_type">): string {
    const [, commentId] = notification.reference_type.split(":");
    const story = storyHref(notification.reference_id);

    return commentId === undefined ? story : `${story}#comment-${commentId}`;
}
