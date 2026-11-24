import { describe, expect, it } from "vitest";
import { makeSessionUser } from "../test-utils/fixtures";
import type { WorkFacets } from "../types/api";
import {
    DEFAULT_FILTERS,
    facetGroups,
    filterChips,
    filtersToParams,
    hiddenReasons,
    isFiltered,
    narrowBy,
    PAGE_SIZE,
    pageFrom,
    parseFilters,
    readerDefaults,
    toApiQuery,
    type WorkFilters,
} from "./filters";

function filters(overrides: Partial<WorkFilters>): WorkFilters {
    return { ...DEFAULT_FILTERS, ...overrides };
}

function facets(overrides: Partial<WorkFacets> = {}): WorkFacets {
    return {
        language: {},
        rating: {},
        status: {},
        genre: {},
        category: {},
        category_names: {},
        length: {},
        ...overrides,
    };
}

describe("parseFilters and filtersToParams", () => {
    it("round-trips every filter through the address bar", () => {
        // given
        const chosen = filters({
            sort: "hits",
            time: "month",
            rating: "all",
            genreA: "Mystery",
            genreB: "Romance",
            language: "es",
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

describe("pageFrom", () => {
    it.each([
        { search: "page=3", want: 3 },
        { search: "", want: 1 },
        { search: "page=0", want: 1 },
        { search: "page=-2", want: 1 },
        { search: "page=abc", want: 1 },
    ])("reads '$search' as page $want", ({ search, want }) => {
        // when
        const got = pageFrom(new URLSearchParams(search));

        // then
        expect(got).toBe(want);
    });
});

describe("toApiQuery", () => {
    it("sends only the chosen filters, with the page as an offset", () => {
        // given
        const chosen = filters({ genreA: "Mystery", characters: ["kazuya", "", "", ""], pairing: true });

        // when
        const got = new URLSearchParams(toApiQuery({ filters: chosen, categoryId: "c-gosick", page: 3 }));

        // then
        expect(Object.fromEntries(got)).toEqual({
            sort: "updated",
            rating: "general-teen",
            genre_a: "Mystery",
            char_a: "kazuya",
            pairing: "1",
            category: "c-gosick",
            limit: String(PAGE_SIZE),
            offset: String(2 * PAGE_SIZE),
        });
    });

    it("ranks a text search by relevance unless the reader chose another order", () => {
        // when
        const relevance = new URLSearchParams(toApiQuery({ filters: DEFAULT_FILTERS, query: "library", page: 1 }));
        const longest = new URLSearchParams(
            toApiQuery({ filters: filters({ sort: "words" }), query: "library", page: 1 }),
        );

        // then
        expect(relevance.get("sort")).toBe("relevance");
        expect(longest.get("sort")).toBe("words");
    });

    it("asks for facet counts only when told to", () => {
        // when
        const plain = new URLSearchParams(toApiQuery({ filters: DEFAULT_FILTERS, page: 1 }));
        const counted = new URLSearchParams(toApiQuery({ filters: DEFAULT_FILTERS, page: 1, facets: true }));

        // then
        expect(plain.has("facets")).toBe(false);
        expect(counted.get("facets")).toBe("1");
    });
});

describe("filterChips", () => {
    it("names each active filter and knows how to remove it", () => {
        // given
        const active = filters({
            genreA: "Mystery",
            characters: ["kazuya", "", "", ""],
            pairing: true,
            language: "es",
        });

        // when
        const chips = filterChips(
            active,
            id => (id === "kazuya" ? "Kazuya Kujou" : id),
            code => (code === "es" ? "Spanish" : code),
        );

        // then
        expect(chips.map(chip => chip.label)).toEqual(["Mystery", "Spanish", "Kazuya Kujou", "In a relationship"]);
        expect(chips[2].without.characters).toEqual(["", "", "", ""]);
        expect(chips[2].without.genreA).toBe("Mystery");
    });

    it("counts the defaults as unfiltered", () => {
        // when
        const plain = isFiltered(DEFAULT_FILTERS);
        const narrowed = isFiltered(filters({ status: "complete" }));

        // then
        expect(plain).toBe(false);
        expect(narrowed).toBe(true);
    });

    it("offers to put back the reader's own default rating", () => {
        // given
        const everything = filters({ rating: "all" });

        // when
        const chips = filterChips(filters({ rating: "general-teen" }), String, String, everything);

        // then
        expect(chips.map(chip => chip.label)).toEqual(["General to Teen"]);
        expect(chips[0].without.rating).toBe("all");
    });
});

describe("readerDefaults", () => {
    const NOW = new Date("2026-11-13T12:00:00Z");
    const reader = makeSessionUser();
    const born = (dob: string) => ({ ...reader, private: { ...reader.private, dob } });

    it("shows a visitor General to Teen stories", () => {
        // when
        const got = readerDefaults(null, NOW);

        // then
        expect(got.rating).toBe("general-teen");
    });

    it("shows a logged-in reader with no birthday, or one of 18 or over, every rating", () => {
        // when
        const noBirthday = readerDefaults(reader, NOW);
        const eighteenToday = readerDefaults(born("2008-11-13"), NOW);

        // then
        expect(noBirthday.rating).toBe("all");
        expect(eighteenToday.rating).toBe("all");
    });

    it("shows a logged-in reader under 18 General to Teen stories", () => {
        // when
        const got = readerDefaults(born("2008-11-14"), NOW);

        // then
        expect(got.rating).toBe("general-teen");
    });

    it("reads a missing rating in the address bar as the reader's default and leaves it out again", () => {
        // given
        const defaults = readerDefaults(reader, NOW);

        // when
        const parsed = parseFilters(new URLSearchParams(""), defaults);
        const params = filtersToParams(parsed, defaults);

        // then
        expect(parsed.rating).toBe("all");
        expect(params.has("rating")).toBe(false);
    });
});

describe("hiddenReasons", () => {
    const reader = makeSessionUser();

    it("tells a visitor the default hides stories until they log in", () => {
        // when
        const got = hiddenReasons(null, DEFAULT_FILTERS, DEFAULT_FILTERS, []);

        // then
        expect(got).toEqual([
            "Stories rated Mature, Explicit or Not rated are hidden because you are not logged in. Choose All ratings in the Request slip to see them.",
        ]);
    });

    it("tells a reader under 18 why, and that their profile hides Mature and Explicit stories", () => {
        // given
        const minor = { ...reader, private: { ...reader.private, dob: "2015-01-01", hide_mature: true } };

        // when
        const got = hiddenReasons(minor, DEFAULT_FILTERS, DEFAULT_FILTERS, []);

        // then
        expect(got).toEqual([
            "Stories rated Mature, Explicit or Not rated are hidden because you are under 18.",
            "Mature and Explicit stories are hidden because Hide Mature and Explicit stories is on in your profile.",
        ]);
    });

    it("names the rating a reader chose in the Request slip", () => {
        // when
        const got = hiddenReasons(reader, filters({ rating: "mature" }), filters({ rating: "all" }), []);

        // then
        expect(got).toEqual(["Your Request slip is set to Mature only."]);
    });

    it("names the only languages a reader shows", () => {
        // when
        const got = hiddenReasons(reader, filters({ rating: "all" }), filters({ rating: "all" }), [
            "English",
            "German",
        ]);

        // then
        expect(got).toEqual([
            "Stories in other languages are hidden because you only show stories in English and German.",
        ]);
    });
});

describe("facetGroups", () => {
    it("labels each count and lists the most common first", () => {
        // given
        const counts = facets({
            genre: { Romance: 1, Mystery: 3 },
            category: { "c-gosick": 4 },
            status: { in_progress: 2, complete: 5 },
            rating: { teen: 2 },
            length: { "over-5k": 3 },
        });

        // when
        const groups = facetGroups(counts, {
            category: id => (id === "c-gosick" ? "GOSICK" : id),
            language: code => code,
        });
        const byKey = new Map(groups.map(group => [group.key, group.facets]));

        // then
        expect(byKey.get("genre")).toEqual([
            { value: "Mystery", label: "Mystery", count: 3 },
            { value: "Romance", label: "Romance", count: 1 },
        ]);
        expect(byKey.get("category")).toEqual([{ value: "c-gosick", label: "GOSICK", count: 4 }]);
        expect(byKey.get("status")).toEqual([
            { value: "complete", label: "Complete", count: 5 },
            { value: "in_progress", label: "In progress", count: 2 },
        ]);
        expect(byKey.get("rating")).toEqual([{ value: "teen", label: "Teen and up", count: 2 }]);
        expect(byKey.get("length")).toEqual([{ value: "over-5k", label: "Over 5,000 words", count: 3 }]);
    });
});

describe("narrowBy", () => {
    it("turns the chosen counts into filters and a category", () => {
        // when
        const got = narrowBy(
            new Map([
                ["category", "c-gosick"],
                ["status", "in_progress"],
                ["genre", "Mystery"],
            ] as const),
        );

        // then
        expect(got.categoryId).toBe("c-gosick");
        expect(got.filters.status).toBe("in-progress");
        expect(got.filters.genreA).toBe("Mystery");
    });

    it("searches every rating until the reader narrows by one", () => {
        // when
        const open = narrowBy(new Map());
        const rated = narrowBy(new Map([["rating", "mature"]] as const));

        // then
        expect(open.filters.rating).toBe("all");
        expect(rated.filters.rating).toBe("mature");
    });
});
