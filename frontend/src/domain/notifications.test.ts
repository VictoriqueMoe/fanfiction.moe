import { describe, expect, it } from "vitest";
import type { UserResponse } from "../types/api";
import { notificationHref, notificationText } from "./notifications";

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
});

describe("notificationHref", () => {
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
});

describe("notificationText for chapters", () => {
    it("says the comment was on a chapter", () => {
        // when
        const got = notificationText({ type: "chapter_commented", actor, count: 1 });

        // then
        expect(got).toBe("Marginalia Moth commented on your chapter");
    });
});
