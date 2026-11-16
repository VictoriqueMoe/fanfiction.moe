import type { CommentList, ReportTargetType, UserResponse, WorkComment } from "../types/api";

export type CommentTarget =
    | { kind: "story"; workId: string }
    | { kind: "chapter"; workId: string; chapterId: string }
    | { kind: "universe"; id: string }
    | { kind: "lore"; id: string }
    | { kind: "character"; id: string }
    | { kind: "announcement"; id: string }
    | { kind: "suggestion"; id: string };

const FAMILIES: Readonly<Record<CommentTarget["kind"], string>> = {
    story: "fanfic-comments",
    chapter: "chapter-comments",
    universe: "universe-comments",
    lore: "lore-comments",
    character: "character-comments",
    announcement: "announcement-comments",
    suggestion: "suggestion-comments",
};

export const COMMENT_REPORT_TYPES: Readonly<Record<CommentTarget["kind"], ReportTargetType>> = {
    story: "fanfic_comment",
    chapter: "chapter_comment",
    universe: "universe_comment",
    lore: "lore_page_comment",
    character: "character_comment",
    announcement: "announcement_comment",
    suggestion: "suggestion_comment",
};

export function commentThreadPath(target: CommentTarget): string {
    switch (target.kind) {
        case "story":
            return `/fanfics/${encodeURIComponent(target.workId)}/comments`;
        case "chapter":
            return `/fanfic-chapters/${encodeURIComponent(target.chapterId)}/comments`;
        case "universe":
            return `/universes/${encodeURIComponent(target.id)}/comments`;
        case "lore":
            return `/lore/${encodeURIComponent(target.id)}/comments`;
        case "character":
            return `/characters/${encodeURIComponent(target.id)}/comments`;
        case "announcement":
            return `/announcements/${encodeURIComponent(target.id)}/comments`;
        case "suggestion":
            return `/suggestions/${encodeURIComponent(target.id)}/comments`;
    }
}

export function commentPath(target: CommentTarget, commentId: string): string {
    return `/${FAMILIES[target.kind]}/${encodeURIComponent(commentId)}`;
}

export function commentOwner(target: CommentTarget): string {
    return target.kind === "story" || target.kind === "chapter" ? target.workId : `${target.kind}:${target.id}`;
}

export function commentScope(target: CommentTarget): string {
    switch (target.kind) {
        case "story":
            return "story";
        case "chapter":
            return target.chapterId;
        default:
            return target.kind;
    }
}

export function commentHeading(target: CommentTarget): string {
    switch (target.kind) {
        case "chapter":
            return "Comments on this chapter";
        case "lore":
            return "Comments on this page";
        default:
            return "Comments";
    }
}

function likedComment(comment: WorkComment, commentId: string, liker: UserResponse, liked: boolean): WorkComment {
    const replies = comment.replies?.map(reply => likedComment(reply, commentId, liker, liked));
    if (comment.id !== commentId || comment.user_liked === liked) {
        return replies === undefined ? comment : { ...comment, replies };
    }

    return {
        ...comment,
        replies,
        user_liked: liked,
        like_count: Math.max(0, comment.like_count + (liked ? 1 : -1)),
        liked_by: liked ? [...comment.liked_by, liker] : comment.liked_by.filter(other => other.id !== liker.id),
    };
}

export function withLike(
    data: CommentList | undefined,
    commentId: string,
    liker: UserResponse,
    liked: boolean,
): CommentList | undefined {
    if (data === undefined) {
        return data;
    }

    return { ...data, comments: data.comments.map(comment => likedComment(comment, commentId, liker, liked)) };
}
