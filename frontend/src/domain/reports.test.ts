import { describe, expect, it } from "vitest";
import type { Report } from "../types/api";
import { reportHref, reportReason } from "./reports";

const subject = { id: "u1", username: "lanternlight", display_name: "Lantern" };

describe("reportHref", () => {
    it.each<{
        name: string;
        report: Pick<Report, "target_type" | "target_id" | "context_id" | "subject">;
        want: string | null;
    }>([
        { name: "a story", report: { target_type: "fanfic", target_id: "s1" }, want: "/stories/s1" },
        {
            name: "a comment on a story",
            report: { target_type: "fanfic_comment", target_id: "c1", context_id: "s1" },
            want: "/stories/s1#comment-c1",
        },
        {
            name: "a comment on a chapter",
            report: { target_type: "chapter_comment", target_id: "c2", context_id: "ch1" },
            want: "/chapters/ch1#comment-c2",
        },
        {
            name: "a comment on a lore page",
            report: { target_type: "lore_page_comment", target_id: "c3", context_id: "l1" },
            want: "/lore/l1#comment-c3",
        },
        {
            name: "a comment on an announcement",
            report: { target_type: "announcement_comment", target_id: "c4", context_id: "a1" },
            want: "/announcements/a1#comment-c4",
        },
        {
            name: "a bookmark note",
            report: { target_type: "bookmark", target_id: "s1", context_id: "u1", subject },
            want: "/users/lanternlight/bookmarks",
        },
        { name: "a member", report: { target_type: "user", target_id: "u1", subject }, want: "/users/lanternlight" },
        {
            name: "a letter, which stays private",
            report: { target_type: "chat_message", target_id: "m1", context_id: "r1" },
            want: null,
        },
    ])("$name", ({ report, want }) => {
        // when
        const got = reportHref(report);

        // then
        expect(got).toBe(want);
    });
});

describe("reportReason", () => {
    it("puts the formatted details after the chosen reason", () => {
        // when
        const got = reportReason("Copied from someone else's work", "<p>From <em>this</em> story</p>");

        // then
        expect(got).toBe("<p>Copied from someone else's work</p><p>From <em>this</em> story</p>");
    });

    it("is the chosen reason alone without details", () => {
        // when
        const got = reportReason("Spam & advertising", "");

        // then
        expect(got).toBe("<p>Spam &amp; advertising</p>");
    });
});
