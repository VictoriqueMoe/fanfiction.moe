import { describe, expect, it } from "vitest";
import {
    authorName,
    browserLanguage,
    storyLanguagesFrom,
    categoryHref,
    chapterHref,
    chapterLabel,
    chapterProgress,
    characterGroups,
    counted,
    countedWithHidden,
    countFormat,
    droppedPlace,
    formatDate,
    genreHref,
    hasRealWarnings,
    chapterToRead,
    isComplete,
    languageName,
    readingMark,
    tagHref,
    workState,
} from "./works";

describe("countedWithHidden", () => {
    it.each([
        { count: 6, hidden: 0, want: "6 stories" },
        { count: 6, hidden: 2, want: "6 stories and 2 hidden due to filters" },
        { count: 1, hidden: 1, want: "1 story and 1 hidden due to filters" },
        { count: 0, hidden: 1200, want: "0 stories and 1,200 hidden due to filters" },
    ])("says $want", ({ count, hidden, want }) => {
        // when
        const got = countedWithHidden(count, hidden, "story", "stories");

        // then
        expect(got).toBe(want);
    });
});

describe("browserLanguage", () => {
    const languages = [
        { code: "en", name: "English" },
        { code: "es", name: "Spanish" },
    ];

    it.each([
        { name: "a browser set to Spanish (Spain)", preferred: ["es-ES", "en"], want: "es" },
        { name: "a first choice the site does not have", preferred: ["tlh", "es"], want: "es" },
        { name: "no choice the site has", preferred: ["tlh"], want: "en" },
    ])("picks the reader's language for $name", ({ preferred, want }) => {
        // when
        const got = browserLanguage(languages, preferred);

        // then
        expect(got).toBe(want);
    });
});

describe("storyLanguagesFrom", () => {
    it.each([
        { name: "nothing saved", stored: null, want: [] },
        { name: "two languages", stored: "en,de", want: ["en", "de"] },
    ])("reads $name", ({ stored, want }) => {
        // when
        const got = storyLanguagesFrom(stored);

        // then
        expect(got).toEqual(want);
    });
});

describe("reading", () => {
    it.each([
        { name: "a story never opened", reading: undefined, want: null },
        { name: "a story opened at chapter 1", reading: { chapter_number: 1, read_through: 0 }, want: "Started" },
        { name: "a story partly read", reading: { chapter_number: 3, read_through: 2 }, want: "Read 2 of 4 chapters" },
        { name: "a story read to the end", reading: { chapter_number: 4, read_through: 4 }, want: "Read" },
        {
            name: "a story read before a chapter was deleted",
            reading: { chapter_number: 5, read_through: 5 },
            want: "Read",
        },
    ])("marks $name", ({ reading, want }) => {
        // when
        const got = readingMark(reading, 4);

        // then
        expect(got).toBe(want);
    });

    it.each([
        { name: "the chapter they are partway through", reading: { chapter_number: 3, read_through: 2 }, want: 3 },
        { name: "the chapter after the last one read", reading: { chapter_number: 2, read_through: 3 }, want: 4 },
        {
            name: "the last chapter when the place was deleted",
            reading: { chapter_number: 9, read_through: 1 },
            want: 4,
        },
        { name: "chapter 1 for a story never opened", reading: { chapter_number: 0, read_through: 0 }, want: 1 },
    ])("carries on from $name", ({ reading, want }) => {
        // when
        const got = chapterToRead(reading, 4);

        // then
        expect(got).toBe(want);
    });
});

describe("chapterProgress", () => {
    it.each([
        { name: "a finished story", count: 3, status: "complete" as const, want: "3/3" },
        { name: "a story with chapters still to come", count: 2, status: "in_progress" as const, want: "2/?" },
    ])("$name reads $want", ({ count, status, want }) => {
        // when
        const got = chapterProgress({ chapter_count: count, status });

        // then
        expect(got).toBe(want);
    });
});

describe("isComplete and workState", () => {
    it.each([
        { name: "a complete story", status: "complete" as const, complete: true, state: "Complete" },
        { name: "a story in progress", status: "in_progress" as const, complete: false, state: "In progress" },
        { name: "a draft", status: "draft" as const, complete: false, state: "Draft" },
    ])("$name", ({ status, complete, state }) => {
        // when
        const gotComplete = isComplete({ status });
        const gotState = workState({ status });

        // then
        expect(gotComplete).toBe(complete);
        expect(gotState).toBe(state);
    });
});

describe("authorName and languageName", () => {
    it("prefers the display name and falls back to the username", () => {
        // when
        const named = authorName({ username: "moth", display_name: "Marginalia Moth" });
        const unnamed = authorName({ username: "moth", display_name: "" });

        // then
        expect(named).toBe("Marginalia Moth");
        expect(unnamed).toBe("moth");
    });

    it("shows a language by name and keeps an unknown code readable", () => {
        // given
        const languages = [{ code: "es", name: "Spanish" }];

        // when
        const known = languageName("es", languages);
        const unknown = languageName("xx", languages);

        // then
        expect(known).toBe("Spanish");
        expect(unknown).toBe("xx");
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
            chapter: { chapter_number: 2, title: "In the Margins" },
            want: "2. In the Margins",
        },
        {
            name: "names an untitled chapter by its number",
            chapter: { chapter_number: 4, title: "" },
            want: "Chapter 4",
        },
    ])("$name", ({ chapter, want }) => {
        // when
        const got = chapterLabel(chapter);

        // then
        expect(got).toBe(want);
    });
});

describe("droppedPlace", () => {
    it.each([
        { name: "after a later story on page one", from: 0, onto: 2, side: "after", offset: 0, want: 3 },
        { name: "before a later story on page one", from: 0, onto: 2, side: "before", offset: 0, want: 2 },
        { name: "before an earlier story on page two", from: 3, onto: 1, side: "before", offset: 20, want: 22 },
        { name: "after an earlier story on page two", from: 3, onto: 1, side: "after", offset: 20, want: 23 },
        { name: "just after itself", from: 1, onto: 1, side: "after", offset: 0, want: null },
        { name: "just before the next story", from: 1, onto: 2, side: "before", offset: 0, want: null },
    ] as const)("puts a story dropped $name at $want", ({ from, onto, side, offset, want }) => {
        // when
        const got = droppedPlace(from, onto, side, offset);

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

    it("escapes a genre so slashes survive the query string", () => {
        // when
        const got = genreHref("Hurt/Comfort");

        // then
        expect(got).toBe("/search?genre=Hurt%2FComfort");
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
    const victorique = { id: "v", name: "Victorique", is_original: false, fan_made: false, category_id: null };
    const kazuya = { id: "k", name: "Kazuya", is_original: false, fan_made: false, category_id: null };
    const avril = { id: "a", name: "Avril", is_original: false, fan_made: false, category_id: null };
    const jane = { id: "j", name: "Jane", is_original: false, fan_made: false, category_id: null };
    const bingley = { id: "b", name: "Bingley", is_original: false, fan_made: false, category_id: null };

    it("puts the unpaired characters first, then romances, friendships, other relationships and side ones", () => {
        // given Kazuya is in a side friendship as well as his romance, Jane and Avril are rivals, and Grevil is alone
        const grevil = { id: "g", name: "Grevil", is_original: false, fan_made: false, category_id: null };
        const characters = [avril, jane, kazuya, bingley, victorique, grevil];
        const pairings = [
            { kind: "platonic" as const, side: true, character_ids: ["k", "a"] },
            { kind: "other" as const, side: false, character_ids: ["j", "a"] },
            { kind: "platonic" as const, side: false, character_ids: ["j", "b"] },
            { kind: "romantic" as const, side: false, character_ids: ["k", "v"] },
        ];

        // when
        const got = characterGroups(characters, pairings);

        // then
        expect(got.map(group => [group.pairing, group.side, group.characters.map(character => character.id)])).toEqual([
            [null, false, ["g"]],
            ["romantic", false, ["k", "v"]],
            ["platonic", false, ["j", "b"]],
            ["other", false, ["j", "a"]],
            ["platonic", true, ["k", "a"]],
        ]);
    });

    it("does not call a pairing with one character left a pairing", () => {
        // given
        const characters = [kazuya];

        // when
        const got = characterGroups(characters, [{ kind: "romantic", side: false, character_ids: ["k", "gone"] }]);

        // then
        expect(got).toEqual([{ pairing: null, side: false, characters }]);
    });
});

describe("formatting", () => {
    it("groups thousands the British way", () => {
        // when
        const got = countFormat.format(124503);

        // then
        expect(got).toBe("124,503");
    });

    it("counts with the singular for one and the plural otherwise", () => {
        // when
        const got = [counted(1, "story", "stories"), counted(0, "story", "stories"), counted(2400, "story", "stories")];

        // then
        expect(got).toEqual(["1 story", "0 stories", "2,400 stories"]);
    });

    it("writes a day, a short month and a year", () => {
        // when
        const got = formatDate("2026-10-29T18:00:00Z");

        // then
        expect(got).toBe("29 Oct 2026");
    });
});
