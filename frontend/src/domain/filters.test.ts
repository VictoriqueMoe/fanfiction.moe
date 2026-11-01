import { describe, expect, it } from "vitest";
import type { WorkCharacter, WorkSummary } from "../types/api";
import {
    DEFAULT_FILTERS,
    facetGroups,
    filterChips,
    filtersToParams,
    lengthBucketOf,
    matchesFacets,
    matchesFilters,
    parseFilters,
    sortWorks,
    type WorkFilters,
} from "./filters";

const NOW = new Date("2026-11-01T12:00:00Z");

function character(id: string, pairing: number | null): WorkCharacter {
    return { id, name: id, is_original: false, pairing_group: pairing };
}

function work(overrides: Partial<WorkSummary> = {}): WorkSummary {
    return {
        id: "w",
        title: "A work",
        author: "someone",
        categories: [{ id: "c-gosick", name: "GOSICK", kind: "media" }],
        characters: [],
        genres: ["Mystery"],
        tags: [],
        rating: "teen",
        warnings: ["none_apply"],
        summary: "",
        language: "English",
        words: 12000,
        chapters_published: 3,
        chapters_expected: 3,
        kudos: 10,
        bookmarks: 1,
        hits: 100,
        comments: 2,
        published_at: "2026-10-01T00:00:00Z",
        updated_at: "2026-10-30T00:00:00Z",
        visibility: "public",
        inspired_by: null,
        ...overrides,
    };
}

function filters(overrides: Partial<WorkFilters>): WorkFilters {
    return { ...DEFAULT_FILTERS, ...overrides };
}

describe("matchesFilters", () => {
    it("keeps Mature and Explicit out by default", () => {
        // given
        const mature = work({ rating: "mature" });

        // when
        const got = matchesFilters(mature, DEFAULT_FILTERS, NOW);

        // then
        expect(got).toBe(false);
    });

    it.each([
        {
            name: "both genres present",
            genreA: "Mystery",
            genreB: "Romance",
            genres: ["Mystery", "Romance"],
            want: true,
        },
        {
            name: "only one of two genres present",
            genreA: "Mystery",
            genreB: "Romance",
            genres: ["Mystery"],
            want: false,
        },
    ])("needs every chosen genre: $name", ({ genreA, genreB, genres, want }) => {
        // when
        const got = matchesFilters(work({ genres }), filters({ genreA, genreB }), NOW);

        // then
        expect(got).toBe(want);
    });

    it("needs every chosen character", () => {
        // given
        const subject = work({ characters: [character("kazuya", null), character("victorique", null)] });

        // when
        const both = matchesFilters(subject, filters({ characters: ["kazuya", "victorique", "", ""] }), NOW);
        const missing = matchesFilters(subject, filters({ characters: ["kazuya", "avril", "", ""] }), NOW);

        // then
        expect(both).toBe(true);
        expect(missing).toBe(false);
    });

    it.each([
        { name: "the two are paired", pairings: [1, 1], want: true },
        { name: "the two only appear together", pairings: [null, null], want: false },
        { name: "each is paired with someone else", pairings: [1, 2], want: false },
    ])("with Pairing ticked, A and B must be paired with each other: $name", ({ pairings, want }) => {
        // given
        const subject = work({ characters: [character("kazuya", pairings[0]), character("victorique", pairings[1])] });

        // when
        const got = matchesFilters(
            subject,
            filters({ characters: ["kazuya", "victorique", "", ""], pairing: true }),
            NOW,
        );

        // then
        expect(got).toBe(want);
    });

    it("with Pairing ticked, checks C with D as a second pairing", () => {
        // given
        const subject = work({
            characters: [character("lizzy", 1), character("darcy", 1), character("jane", 2), character("bingley", 2)],
        });

        // when
        const got = matchesFilters(
            subject,
            filters({ characters: ["lizzy", "darcy", "jane", "bingley"], pairing: true }),
            NOW,
        );

        // then
        expect(got).toBe(true);
    });

    it.each([
        { name: "leaves out a work with either character", withoutPairing: false, pairings: [null, null], want: false },
        { name: "keeps a work where they appear unpaired", withoutPairing: true, pairings: [null, null], want: true },
        { name: "leaves out a work where they are paired", withoutPairing: true, pairings: [1, 1], want: false },
    ])("Without characters $name", ({ withoutPairing, pairings, want }) => {
        // given
        const subject = work({ characters: [character("kazuya", pairings[0]), character("avril", pairings[1])] });

        // when
        const got = matchesFilters(subject, filters({ withoutCharacters: ["kazuya", "avril"], withoutPairing }), NOW);

        // then
        expect(got).toBe(want);
    });

    it("leaves out a work with the excluded genre", () => {
        // when
        const got = matchesFilters(work({ genres: ["Mystery", "Angst"] }), filters({ withoutGenre: "Angst" }), NOW);

        // then
        expect(got).toBe(false);
    });

    it.each([
        { name: "complete wants every planned chapter up", status: "complete" as const, expected: 5, want: false },
        { name: "in progress takes an open-ended work", status: "in-progress" as const, expected: null, want: true },
    ])("status: $name", ({ status, expected, want }) => {
        // when
        const got = matchesFilters(work({ chapters_expected: expected }), filters({ status }), NOW);

        // then
        expect(got).toBe(want);
    });

    it("drops works not updated within the chosen time range", () => {
        // when
        const got = matchesFilters(work({ updated_at: "2026-09-01T00:00:00Z" }), filters({ time: "week" }), NOW);

        // then
        expect(got).toBe(false);
    });
});

describe("parseFilters and filtersToParams", () => {
    it("round-trips every filter through the address bar", () => {
        // given
        const chosen = filters({
            sort: "kudos",
            time: "month",
            rating: "all",
            genreA: "Mystery",
            genreB: "Romance",
            language: "English",
            length: "over-10k",
            status: "complete",
            characters: ["kazuya", "victorique", "", ""],
            pairing: true,
            withoutGenre: "Angst",
            withoutCharacters: ["avril", ""],
            withoutPairing: false,
        });

        // when
        const got = parseFilters(filtersToParams(chosen));

        // then
        expect(got).toEqual(chosen);
    });

    it("leaves defaults out of the address bar", () => {
        // when
        const got = filtersToParams(DEFAULT_FILTERS).toString();

        // then
        expect(got).toBe("");
    });

    it("ignores values it does not know", () => {
        // when
        const got = parseFilters(new URLSearchParams("sort=random&rating=everything"));

        // then
        expect(got).toEqual(DEFAULT_FILTERS);
    });
});

describe("filterChips", () => {
    it("names each active filter and knows how to remove it", () => {
        // given
        const active = filters({ genreA: "Mystery", characters: ["kazuya", "", "", ""], pairing: true });

        // when
        const chips = filterChips(active, id => (id === "kazuya" ? "Kazuya Kujou" : id));

        // then
        expect(chips.map(chip => chip.label)).toEqual(["Mystery", "Kazuya Kujou", "As a pairing"]);
        expect(chips[1].without.characters).toEqual(["", "", "", ""]);
        expect(chips[1].without.genreA).toBe("Mystery");
    });
});

describe("sortWorks", () => {
    it("puts the highest value first", () => {
        // given
        const works = [work({ id: "few", kudos: 2 }), work({ id: "many", kudos: 90 })];

        // when
        const got = sortWorks(works, "kudos");

        // then
        expect(got.map(candidate => candidate.id)).toEqual(["many", "few"]);
    });
});

describe("facets", () => {
    it.each([
        { words: 800, want: "under-1k" },
        { words: 4999, want: "under-5k" },
        { words: 9000, want: "over-5k" },
        { words: 62000, want: "over-50k" },
        { words: 250000, want: "over-100k" },
    ])("puts $words words in $want", ({ words, want }) => {
        // when
        const got = lengthBucketOf(words);

        // then
        expect(got).toBe(want);
    });

    it("counts each value across the results, most common first", () => {
        // given
        const works = [
            work({ genres: ["Mystery", "Romance"] }),
            work({ genres: ["Mystery"] }),
            work({ categories: [{ id: "c-x", name: "Psycho-Pass", kind: "media" }] }),
        ];

        // when
        const genres = facetGroups(works).find(group => group.key === "genre");

        // then
        expect(genres?.facets).toEqual([
            { value: "Mystery", label: "Mystery", count: 3 },
            { value: "Romance", label: "Romance", count: 1 },
        ]);
    });

    it("narrows to works that carry every chosen value", () => {
        // given
        const subject = work({ genres: ["Mystery"], language: "Français" });

        // when
        const kept = matchesFacets(subject, new Map([["genre", "Mystery"]]));
        const dropped = matchesFacets(
            subject,
            new Map([
                ["genre", "Mystery"],
                ["language", "English"],
            ]),
        );

        // then
        expect(kept).toBe(true);
        expect(dropped).toBe(false);
    });
});
