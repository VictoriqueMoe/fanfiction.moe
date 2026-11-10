import { describe, expect, it } from "vitest";
import { announcedBy, announcementHref, announcementHtml, isUnseen, wasEdited } from "./announcements";

describe("announcementHtml", () => {
    it("turns markdown into the page's HTML", () => {
        // when
        const got = announcementHtml("## Big news\n\nCome **today**, see [the shelves](https://example.com).");

        // then
        expect(got).toContain("<h2>Big news</h2>");
        expect(got).toContain("<strong>today</strong>");
        expect(got).toContain('<a href="https://example.com">the shelves</a>');
    });
});

describe("announcementHref", () => {
    it("links to the announcement's own page", () => {
        // when
        const got = announcementHref("a1");

        // then
        expect(got).toBe("/announcements/a1");
    });
});

describe("announcedBy", () => {
    it("names the member of staff who wrote it", () => {
        // when
        const got = announcedBy({ author: { id: "u1", username: "victorica", display_name: "Victorica" } });

        // then
        expect(got).toBe("Victorica");
    });

    it("says who wrote it once their account is gone", () => {
        // when
        const got = announcedBy({ author: null });

        // then
        expect(got).toBe("A former member of staff");
    });
});

describe("wasEdited", () => {
    it.each([
        { name: "an untouched announcement", updated: "2026-11-10T09:00:00Z", want: false },
        { name: "an announcement changed later", updated: "2026-11-10T10:00:00Z", want: true },
    ])("$name", ({ updated, want }) => {
        // when
        const got = wasEdited({ created_at: "2026-11-10T09:00:00Z", updated_at: updated });

        // then
        expect(got).toBe(want);
    });
});

describe("isUnseen", () => {
    it.each([
        { name: "nothing announced", latest: null, seen: null, want: false },
        { name: "a reader who has seen nothing yet", latest: { id: "a1" }, seen: null, want: true },
        { name: "a reader who has seen an older one", latest: { id: "a2" }, seen: "a1", want: true },
        { name: "a reader who has seen the latest", latest: { id: "a2" }, seen: "a2", want: false },
    ])("$name", ({ latest, seen, want }) => {
        // when
        const got = isUnseen(latest, seen);

        // then
        expect(got).toBe(want);
    });
});
