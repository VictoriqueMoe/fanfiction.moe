import type { AppNotification, NotificationType } from "../types/api";
import { storyHref } from "./works";

const VERBS: Readonly<Record<Exclude<NotificationType, "characters_ready">, string>> = {
    mention: "mentioned you",
    comment_liked: "liked your comment",
    content_edited: "edited your comment",
    fanfic_commented: "commented on your story",
    fanfic_comment_reply: "replied to your comment",
    fanfic_comment_liked: "liked your comment",
    chapter_commented: "commented on your chapter",
    chapter_comment_reply: "replied to your comment",
    story_updated: "posted a new chapter of a story you follow",
    author_posted: "posted a new story",
    series_updated: "added a story to a series you follow",
    fandom_story: "filed a new story in a fandom you follow",
    universe_story: "filed a new story in a universe you follow",
    universe_lore: "added a lore page to a universe you follow",
    universe_character: "added a character to a universe you follow",
    character_story: "wrote a story with a character you follow",
    pairing_story: "wrote a story with a relationship you follow",
    universe_commented: "commented on your universe",
    universe_comment_reply: "replied to your comment",
    lore_commented: "commented on your lore page",
    lore_comment_reply: "replied to your comment",
    character_commented: "commented on your character",
    character_comment_reply: "replied to your comment",
    announcement_commented: "commented on your announcement",
    announcement_comment_reply: "replied to your comment",
    story_inspired: "wrote a story inspired by yours",
    chat_message: "sent you a letter",
    story_refiled: "moved your story to another fandom",
    character_removed: "took a character off your story",
    report: "sent a report",
    report_resolved: "dealt with your report",
    suggestion_made: "made a suggestion",
    suggestion_done: "marked your suggestion as done",
    suggestion_commented: "commented on your suggestion",
    suggestion_comment_reply: "replied to your comment",
};

const UNNAMED_ACTORS: Readonly<Partial<Record<NotificationType, string>>> = {
    report_resolved: "A moderator",
};

const FIXED_PAGES: Readonly<Record<string, string>> = {
    report: "/admin/reports",
    report_resolved: "/notifications",
};

const PAGES: Readonly<Record<string, string>> = {
    category: "/categories",
    chapter: "/chapters",
    chapter_comment: "/chapters",
    universe_comment: "/universes",
    lore_page: "/lore",
    lore_page_comment: "/lore",
    character: "/characters",
    character_comment: "/characters",
    announcement: "/announcements",
    announcement_comment: "/announcements",
    suggestion: "/suggestions",
    suggestion_comment: "/suggestions",
    chat_message: "/messages",
};

export function notificationText(notification: Pick<AppNotification, "type" | "actor" | "count" | "message">): string {
    if (notification.type === "characters_ready") {
        return `The characters for ${notification.message ?? "your fandom"} are ready to pick`;
    }

    const actor =
        notification.actor.display_name ||
        notification.actor.username ||
        (UNNAMED_ACTORS[notification.type] ?? "Someone");

    if (notification.type === "chat_message") {
        return notification.count > 1
            ? `${actor} sent you ${notification.count} letters`
            : `${actor} ${VERBS.chat_message}`;
    }

    const others = notification.count > 1 ? ` and ${notification.count - 1} more` : "";

    return `${actor}${others} ${VERBS[notification.type]}`;
}

export function notificationDetail(notification: Pick<AppNotification, "type" | "message">): string {
    if (notification.type === "characters_ready") {
        return "";
    }

    return notification.message ?? "";
}

export function notificationHref(notification: Pick<AppNotification, "reference_id" | "reference_type">): string {
    const [kind, childId] = notification.reference_type.split(":");
    const fixed = FIXED_PAGES[kind];
    if (fixed !== undefined) {
        return fixed;
    }

    const base = PAGES[kind];
    const page =
        base === undefined
            ? storyHref(notification.reference_id)
            : `${base}/${encodeURIComponent(notification.reference_id)}`;
    const anchor = kind === "chat_message" ? "message" : "comment";

    return childId === undefined ? page : `${page}#${anchor}-${childId}`;
}
