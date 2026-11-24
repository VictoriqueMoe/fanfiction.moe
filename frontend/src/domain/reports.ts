import type { Report, ReportTargetType } from "../types/api";
import { profileHref } from "./profile";
import { escapeAttribute } from "./storyPictures";
import { storyHref } from "./works";

export const REPORT_REASONS: readonly string[] = [
    "Harassment, hate or threats",
    "Spam or advertising",
    "Wrong rating or missing warnings",
    "Copied from someone else's work",
    "Sexual content involving minors",
    "Something else",
];

export const OTHER_REASON = "Something else";

export const REPORT_TARGET_LABELS: Readonly<Record<ReportTargetType, string>> = {
    fanfic: "story",
    chapter: "chapter",
    fanfic_comment: "comment on a story",
    chapter_comment: "comment on a chapter",
    universe_comment: "comment on a universe",
    lore_page_comment: "comment on a lore page",
    character_comment: "comment on a character",
    announcement_comment: "comment on an announcement",
    suggestion_comment: "comment on a suggestion",
    bookmark: "bookmark note",
    universe: "universe",
    lore_page: "lore page",
    character: "character",
    user: "member",
    chat_message: "letter",
};

const COMMENT_PAGES: Readonly<Partial<Record<ReportTargetType, string>>> = {
    chapter_comment: "/chapters",
    universe_comment: "/universes",
    lore_page_comment: "/lore",
    character_comment: "/characters",
    announcement_comment: "/announcements",
    suggestion_comment: "/suggestions",
};

export function reportReason(preset: string, details: string): string {
    return `<p>${escapeAttribute(preset)}</p>${details}`;
}

export function reportHref(
    report: Pick<Report, "target_type" | "target_id" | "context_id" | "subject">,
): string | null {
    const id = encodeURIComponent(report.target_id);
    const context = encodeURIComponent(report.context_id ?? "");

    switch (report.target_type) {
        case "fanfic":
            return storyHref(report.target_id);
        case "chapter":
            return `/chapters/${id}`;
        case "fanfic_comment":
            return `${storyHref(report.context_id ?? "")}#comment-${id}`;
        case "chapter_comment":
        case "universe_comment":
        case "lore_page_comment":
        case "character_comment":
        case "announcement_comment":
        case "suggestion_comment":
            return `${COMMENT_PAGES[report.target_type]}/${context}#comment-${id}`;
        case "universe":
            return `/universes/${id}`;
        case "lore_page":
            return `/lore/${id}`;
        case "character":
            return `/characters/${id}`;
        case "bookmark":
            return report.subject === undefined ? null : profileHref(report.subject.username, "bookmarks");
        case "user":
            return report.subject === undefined ? null : profileHref(report.subject.username);
        case "chat_message":
            return null;
    }
}
