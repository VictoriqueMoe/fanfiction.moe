export type CommentTarget = { kind: "story"; workId: string } | { kind: "chapter"; workId: string; chapterId: string };

export function commentThreadPath(target: CommentTarget): string {
    return target.kind === "story"
        ? `/fanfics/${encodeURIComponent(target.workId)}/comments`
        : `/fanfic-chapters/${encodeURIComponent(target.chapterId)}/comments`;
}

export function commentPath(target: CommentTarget, commentId: string): string {
    const family = target.kind === "story" ? "fanfic-comments" : "chapter-comments";

    return `/${family}/${encodeURIComponent(commentId)}`;
}

export function commentScope(target: CommentTarget): string {
    return target.kind === "story" ? "story" : target.chapterId;
}
