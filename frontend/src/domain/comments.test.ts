import { describe, expect, it } from "vitest";
import type { CommentList, WorkComment } from "../types/api";
import { type CommentTarget, commentOwner, commentPath, commentScope, commentThreadPath, withLike } from "./comments";

const story: CommentTarget = { kind: "story", workId: "w1" };
const chapter: CommentTarget = { kind: "chapter", workId: "w1", chapterId: "c3" };
const lore: CommentTarget = { kind: "lore", id: "p2" };
const character: CommentTarget = { kind: "character", id: "ch7" };

describe("comment targets", () => {
    it.each([
        { name: "a story's thread", got: () => commentThreadPath(story), want: "/fanfics/w1/comments" },
        { name: "a chapter's thread", got: () => commentThreadPath(chapter), want: "/fanfic-chapters/c3/comments" },
        { name: "a story comment", got: () => commentPath(story, "k9"), want: "/fanfic-comments/k9" },
        { name: "a chapter comment", got: () => commentPath(chapter, "k9"), want: "/chapter-comments/k9" },
        { name: "a story's cache scope", got: () => commentScope(story), want: "story" },
        { name: "a chapter's cache scope", got: () => commentScope(chapter), want: "c3" },
        { name: "a lore page's thread", got: () => commentThreadPath(lore), want: "/lore/p2/comments" },
        { name: "a character comment", got: () => commentPath(character, "k9"), want: "/character-comments/k9" },
        { name: "a chapter's cache owner", got: () => commentOwner(chapter), want: "w1" },
        { name: "a character's cache owner", got: () => commentOwner(character), want: "character:ch7" },
    ])("address $name", ({ got, want }) => {
        // when
        const path = got();

        // then
        expect(path).toBe(want);
    });
});

describe("withLike", () => {
    const liker = { id: "me", username: "me", display_name: "Me" };
    const other = { id: "them", username: "them", display_name: "Them" };
    const reply: WorkComment = {
        id: "r1",
        author: other,
        body: "Thanks!",
        media: [],
        like_count: 0,
        user_liked: false,
        liked_by: [],
        is_author: true,
        created_at: "2026-11-10T09:00:00Z",
    };
    const list: CommentList = {
        comments: [{ ...reply, id: "k1", is_author: false, like_count: 1, liked_by: [other], replies: [reply] }],
        total: 1,
        limit: 20,
        offset: 0,
    };

    it("marks a reply liked by you without touching its thread", () => {
        // when
        const liked = withLike(list, "r1", liker, true);

        // then
        expect(liked?.comments[0]).toMatchObject({ like_count: 1, user_liked: false, liked_by: [other] });
        expect(liked?.comments[0].replies?.[0]).toMatchObject({ like_count: 1, user_liked: true, liked_by: [liker] });
    });

    it("takes your like off a comment and leaves the others' likes", () => {
        // given
        const liked = withLike(list, "k1", liker, true);

        // when
        const unliked = withLike(liked, "k1", liker, false);

        // then
        expect(liked?.comments[0]).toMatchObject({ like_count: 2, user_liked: true, liked_by: [other, liker] });
        expect(unliked?.comments[0]).toMatchObject({ like_count: 1, user_liked: false, liked_by: [other] });
    });

    it("counts a like once when it is reported twice", () => {
        // when
        const twice = withLike(withLike(list, "k1", liker, true), "k1", liker, true);

        // then
        expect(twice?.comments[0].like_count).toBe(2);
    });
});
