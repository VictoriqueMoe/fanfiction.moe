import { describe, expect, it } from "vitest";
import {
    categoryHref,
    chapterHref,
    chapterLabel,
    chapterProgress,
    characterGroups,
    countFormat,
    formatDate,
    hasRealWarnings,
    isComplete,
    tagHref,
} from "./works";

describe("chapterProgress", () => {
    it.each([
        { name: "a finished work", published: 3, expected: 3, want: "3/3" },
        { name: "a work whose length is still open", published: 2, expected: null, want: "2/?" },
    ])("$name reads $want", ({ published, expected, want }) => {
        // when
        const got = chapterProgress({ chapters_published: published, chapters_expected: expected });

        // then
        expect(got).toBe(want);
    });
});

describe("isComplete", () => {
    it.each([
        { name: "every planned chapter is up", published: 3, expected: 3, want: true },
        { name: "chapters are still to come", published: 2, expected: 5, want: false },
        { name: "the author has not said how long it is", published: 9, expected: null, want: false },
    ])("$name", ({ published, expected, want }) => {
        // when
        const got = isComplete({ chapters_published: published, chapters_expected: expected });

        // then
        expect(got).toBe(want);
    });
});

describe("hasRealWarnings", () => {
    it("treats 'no archive warnings apply' as no warning", () => {
        // when
        const got = hasRealWarnings(["none_apply"]);

        // then
        expect(got).toBe(false);
    });

    it("spots a real warning among the choices", () => {
        // when
        const got = hasRealWarnings(["none_apply", "graphic_violence"]);

        // then
        expect(got).toBe(true);
    });
});

describe("chapterLabel", () => {
    it.each([
        {
            name: "numbers a titled chapter",
            chapter: { number: 2, title: "In the Margins" },
            want: "2. In the Margins",
        },
        { name: "names an untitled chapter by its number", chapter: { number: 4, title: "" }, want: "Chapter 4" },
    ])("$name", ({ chapter, want }) => {
        // when
        const got = chapterLabel(chapter);

        // then
        expect(got).toBe(want);
    });
});

describe("links", () => {
    it("escapes a tag so slashes and ampersands survive the query string", () => {
        // when
        const got = tagHref("Hurt/Comfort & co");

        // then
        expect(got).toBe("/search?tag=Hurt%2FComfort%20%26%20co");
    });

    it("points at a chapter by its number", () => {
        // when
        const got = chapterHref("w-lantern", 3);

        // then
        expect(got).toBe("/stories/w-lantern/chapters/3");
    });

    it.each([
        {
            name: "a fandom opens its stories page",
            category: { id: "c-gosick", kind: "media" },
            want: "/categories/c-gosick",
        },
        {
            name: "a universe opens its stories tab",
            category: { id: "c-ashfall", kind: "universe" },
            want: "/universes/c-ashfall/stories",
        },
    ])("$name", ({ category, want }) => {
        // when
        const got = categoryHref(category);

        // then
        expect(got).toBe(want);
    });
});

describe("characterGroups", () => {
    const victorique = { id: "v", name: "Victorique", is_original: false };
    const kazuya = { id: "k", name: "Kazuya", is_original: false };
    const avril = { id: "a", name: "Avril", is_original: false };
    const jane = { id: "j", name: "Jane", is_original: false };
    const bingley = { id: "b", name: "Bingley", is_original: false };

    it("puts pairings first, in pairing order, then the unpaired characters", () => {
        // given
        const characters = [
            { ...avril, pairing_group: null },
            { ...jane, pairing_group: 2 },
            { ...kazuya, pairing_group: 1 },
            { ...bingley, pairing_group: 2 },
            { ...victorique, pairing_group: 1 },
        ];

        // when
        const got = characterGroups(characters);

        // then
        expect(got.map(group => [group.pairing, group.characters.map(character => character.id)])).toEqual([
            [true, ["k", "v"]],
            [true, ["j", "b"]],
            [false, ["a"]],
        ]);
    });

    it("does not call a pairing group with one member a pairing", () => {
        // given
        const characters = [{ ...kazuya, pairing_group: 1 }];

        // when
        const got = characterGroups(characters);

        // then
        expect(got).toEqual([{ pairing: false, characters }]);
    });
});

describe("formatting", () => {
    it("groups thousands the British way", () => {
        // when
        const got = countFormat.format(124503);

        // then
        expect(got).toBe("124,503");
    });

    it("writes a day, a short month and a year", () => {
        // when
        const got = formatDate("2026-10-29T18:00:00Z");

        // then
        expect(got).toBe("29 Oct 2026");
    });
});
