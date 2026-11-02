import { describe, expect, it } from "vitest";
import { type CommentTarget, commentPath, commentScope, commentThreadPath } from "./comments";

const story: CommentTarget = { kind: "story", workId: "w1" };
const chapter: CommentTarget = { kind: "chapter", workId: "w1", chapterId: "c3" };

describe("comment targets", () => {
    it.each([
        { name: "a story's thread", got: () => commentThreadPath(story), want: "/fanfics/w1/comments" },
        { name: "a chapter's thread", got: () => commentThreadPath(chapter), want: "/fanfic-chapters/c3/comments" },
        { name: "a story comment", got: () => commentPath(story, "k9"), want: "/fanfic-comments/k9" },
        { name: "a chapter comment", got: () => commentPath(chapter, "k9"), want: "/chapter-comments/k9" },
        { name: "a story's cache scope", got: () => commentScope(story), want: "story" },
        { name: "a chapter's cache scope", got: () => commentScope(chapter), want: "c3" },
    ])("address $name", ({ got, want }) => {
        // when
        const path = got();

        // then
        expect(path).toBe(want);
    });
});
