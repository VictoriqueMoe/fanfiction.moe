import { describe, expect, it } from "vitest";
import type { UserResponse } from "../types/api";
import { notificationDetail, notificationHref, notificationText } from "./notifications";

const actor: UserResponse = { id: "u-1", username: "moth", display_name: "Marginalia Moth" };

describe("notificationText", () => {
    it("names the actor and what they did", () => {
        // when
        const got = notificationText({ type: "fanfic_commented", actor, count: 1 });

        // then
        expect(got).toBe("Marginalia Moth commented on your story");
    });

    it("folds repeats into a count of others", () => {
        // when
        const got = notificationText({ type: "fanfic_comment_liked", actor, count: 3 });

        // then
        expect(got).toBe("Marginalia Moth and 2 more liked your comment");
    });

    it("never names the moderator who dealt with a report", () => {
        // given the server sends no actor for it
        const nobody: UserResponse = { id: "00000000-0000-0000-0000-000000000000", username: "", display_name: "" };

        // when
        const got = notificationText({ type: "report_resolved", actor: nobody, count: 1 });

        // then
        expect(got).toBe("A moderator dealt with your report");
    });

    it("says whose characters arrived without naming anyone", () => {
        // given
        const nobody: UserResponse = { id: "00000000-0000-0000-0000-000000000000", username: "", display_name: "" };

        // when
        const got = notificationText({ type: "characters_ready", actor: nobody, count: 1, message: "Attack on Titan" });

        // then
        expect(got).toBe("The characters for Attack on Titan are ready to pick");
    });
});

describe("notificationDetail", () => {
    it("shows what the note carries, such as a comment's opening", () => {
        // when
        const got = notificationDetail({ type: "fanfic_commented", message: "I loved the library scene" });

        // then
        expect(got).toBe("I loved the library scene");
    });

    it("does not repeat the fandom name the characters note already says", () => {
        // when
        const got = notificationDetail({ type: "characters_ready", message: "Attack on Titan" });

        // then
        expect(got).toBe("");
    });
});

describe("notificationHref", () => {
    it.each([
        { type: "report", want: "/admin/reports" },
        { type: "report_resolved", want: "/notifications" },
        { type: "category", want: "/categories/00000000-0000-0000-0000-000000000000" },
    ])("sends a $type note to $want", ({ type, want }) => {
        // when
        const got = notificationHref({ reference_id: "00000000-0000-0000-0000-000000000000", reference_type: type });

        // then
        expect(got).toBe(want);
    });

    it("points a story notification at the story", () => {
        // when
        const got = notificationHref({ reference_id: "s-1", reference_type: "fanfic" });

        // then
        expect(got).toBe("/stories/s-1");
    });

    it("points a comment notification at the comment on the story", () => {
        // when
        const got = notificationHref({ reference_id: "s-1", reference_type: "fanfic_comment:c-9" });

        // then
        expect(got).toBe("/stories/s-1#comment-c-9");
    });

    it("points a chapter comment notification at the comment on that chapter", () => {
        // when
        const got = notificationHref({ reference_id: "ch-4", reference_type: "chapter_comment:c-9" });

        // then
        expect(got).toBe("/chapters/ch-4#comment-c-9");
    });

    it("points a mention in an announcement at that announcement", () => {
        // when
        const got = notificationHref({ reference_id: "a-1", reference_type: "announcement" });

        // then
        expect(got).toBe("/announcements/a-1");
    });

    it("points a new chapter notification at that chapter", () => {
        // when
        const got = notificationHref({ reference_id: "ch-5", reference_type: "chapter" });

        // then
        expect(got).toBe("/chapters/ch-5");
    });

    it.each([
        { kind: "universe_comment", want: "/universes/x-1#comment-c-9" },
        { kind: "lore_page_comment", want: "/lore/x-1#comment-c-9" },
        { kind: "character_comment", want: "/characters/x-1#comment-c-9" },
        { kind: "announcement_comment", want: "/announcements/x-1#comment-c-9" },
    ])("points a $kind notification at the comment where it was left", ({ kind, want }) => {
        // when
        const got = notificationHref({ reference_id: "x-1", reference_type: `${kind}:c-9` });

        // then
        expect(got).toBe(want);
    });
});

describe("letters", () => {
    it.each([
        { count: 1, want: "Marginalia Moth sent you a letter" },
        { count: 3, want: "Marginalia Moth sent you 3 letters" },
    ])("counts $count letters from one writer", ({ count, want }) => {
        // when
        const got = notificationText({ type: "chat_message", actor, count });

        // then
        expect(got).toBe(want);
    });

    it("points a letter notification at that letter", () => {
        // when
        const got = notificationHref({ reference_id: "r-1", reference_type: "chat_message:m-2" });

        // then
        expect(got).toBe("/messages/r-1#message-m-2");
    });
});

describe("notificationText for universes", () => {
    it("says what was commented on or inspired", () => {
        // when
        const got = [
            notificationText({ type: "lore_commented", actor, count: 1 }),
            notificationText({ type: "character_commented", actor, count: 1 }),
            notificationText({ type: "story_inspired", actor, count: 1 }),
        ];

        // then
        expect(got).toEqual([
            "Marginalia Moth commented on your lore page",
            "Marginalia Moth commented on your character",
            "Marginalia Moth wrote a story inspired by yours",
        ]);
    });
});

describe("notificationText for things you follow", () => {
    it("says which kind of update arrived", () => {
        // when
        const got = [
            notificationText({ type: "story_updated", actor, count: 1 }),
            notificationText({ type: "author_posted", actor, count: 1 }),
            notificationText({ type: "series_updated", actor, count: 1 }),
        ];

        // then
        expect(got).toEqual([
            "Marginalia Moth posted a new chapter of a story you follow",
            "Marginalia Moth posted a new story",
            "Marginalia Moth added a story to a series you follow",
        ]);
    });
});

describe("notifications for universes, characters and pairings you follow", () => {
    it("says what arrived, with the universe, character or pairing as the detail", () => {
        // when
        const got = [
            notificationText({ type: "fandom_story", actor, count: 1 }),
            notificationText({ type: "universe_story", actor, count: 1 }),
            notificationText({ type: "universe_lore", actor, count: 1 }),
            notificationText({ type: "universe_character", actor, count: 1 }),
            notificationText({ type: "character_story", actor, count: 1 }),
            notificationText({ type: "pairing_story", actor, count: 1 }),
            notificationDetail({ type: "pairing_story", message: "Victorique de Blois × Kazuya Kujou" }),
        ];

        // then
        expect(got).toEqual([
            "Marginalia Moth filed a new story in a fandom you follow",
            "Marginalia Moth filed a new story in a universe you follow",
            "Marginalia Moth added a lore page to a universe you follow",
            "Marginalia Moth added a character to a universe you follow",
            "Marginalia Moth wrote a story with a character you follow",
            "Marginalia Moth wrote a story with a relationship you follow",
            "Victorique de Blois × Kazuya Kujou",
        ]);
    });

    it.each([
        { type: "lore_page", want: "/lore/x-1" },
        { type: "character", want: "/characters/x-1" },
    ])("points a new $type at its page", ({ type, want }) => {
        // when
        const got = notificationHref({ reference_id: "x-1", reference_type: type });

        // then
        expect(got).toBe(want);
    });
});

describe("suggestions", () => {
    it("says a suggestion was made or marked done", () => {
        // when
        const got = [
            notificationText({ type: "suggestion_made", actor, count: 1 }),
            notificationText({ type: "suggestion_done", actor, count: 1 }),
        ];

        // then
        expect(got).toEqual(["Marginalia Moth made a suggestion", "Marginalia Moth marked your suggestion as done"]);
    });

    it("points either note at the suggestion itself", () => {
        // when
        const got = notificationHref({ reference_id: "sg-1", reference_type: "suggestion" });

        // then
        expect(got).toBe("/suggestions/sg-1");
    });
});

describe("notificationText for chapters", () => {
    it("says the comment was on a chapter", () => {
        // when
        const got = notificationText({ type: "chapter_commented", actor, count: 1 });

        // then
        expect(got).toBe("Marginalia Moth commented on your chapter");
    });
});
