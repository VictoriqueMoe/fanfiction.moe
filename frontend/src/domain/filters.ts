import type { Rating, WorkSummary } from "../types/api";
import { isComplete, RATING_LABELS } from "./works";

export type SortOrder = "updated" | "published" | "kudos" | "bookmarks" | "hits" | "words";

export type TimeRange = "all" | "week" | "month" | "half-year" | "year";

export type RatingRange = "all" | "general-teen" | "general" | "teen" | "mature" | "explicit" | "mature-explicit";

export type LengthBucket =
    | "all"
    | "under-1k"
    | "under-5k"
    | "over-5k"
    | "over-10k"
    | "over-30k"
    | "over-50k"
    | "over-100k";

export type StatusFilter = "all" | "complete" | "in-progress";

export type CharacterSlots = readonly [string, string, string, string];

export type WorkFilters = {
    sort: SortOrder;
    time: TimeRange;
    rating: RatingRange;
    genreA: string;
    genreB: string;
    language: string;
    length: LengthBucket;
    status: StatusFilter;
    characters: CharacterSlots;
    pairing: boolean;
    withoutGenre: string;
    withoutCharacters: readonly [string, string];
    withoutPairing: boolean;
};

export type FilterOption<T extends string> = {
    value: T;
    label: string;
};

export const DEFAULT_FILTERS: WorkFilters = {
    sort: "updated",
    time: "all",
    rating: "general-teen",
    genreA: "",
    genreB: "",
    language: "",
    length: "all",
    status: "all",
    characters: ["", "", "", ""],
    pairing: false,
    withoutGenre: "",
    withoutCharacters: ["", ""],
    withoutPairing: false,
};

export const SORT_OPTIONS: readonly FilterOption<SortOrder>[] = [
    { value: "updated", label: "Recently updated" },
    { value: "published", label: "Recently published" },
    { value: "kudos", label: "Most kudos" },
    { value: "bookmarks", label: "Most bookmarks" },
    { value: "hits", label: "Most hits" },
    { value: "words", label: "Longest first" },
];

export const TIME_OPTIONS: readonly FilterOption<TimeRange>[] = [
    { value: "all", label: "Any time" },
    { value: "week", label: "Updated this week" },
    { value: "month", label: "Updated this month" },
    { value: "half-year", label: "Updated in the last 6 months" },
    { value: "year", label: "Updated this year" },
];

export const RATING_RANGE_OPTIONS: readonly FilterOption<RatingRange>[] = [
    { value: "general-teen", label: "General to Teen" },
    { value: "all", label: "All ratings" },
    { value: "general", label: "General only" },
    { value: "teen", label: "Teen only" },
    { value: "mature", label: "Mature only" },
    { value: "explicit", label: "Explicit only" },
    { value: "mature-explicit", label: "Mature and Explicit" },
];

export const LENGTH_OPTIONS: readonly FilterOption<LengthBucket>[] = [
    { value: "all", label: "Any length" },
    { value: "under-1k", label: "Under 1,000 words" },
    { value: "under-5k", label: "Under 5,000 words" },
    { value: "over-5k", label: "Over 5,000 words" },
    { value: "over-10k", label: "Over 10,000 words" },
    { value: "over-30k", label: "Over 30,000 words" },
    { value: "over-50k", label: "Over 50,000 words" },
    { value: "over-100k", label: "Over 100,000 words" },
];

export const STATUS_OPTIONS: readonly FilterOption<StatusFilter>[] = [
    { value: "all", label: "Complete or in progress" },
    { value: "complete", label: "Complete" },
    { value: "in-progress", label: "In progress" },
];

const RATINGS_IN_RANGE: Readonly<Record<RatingRange, readonly Rating[]>> = {
    all: ["general", "teen", "mature", "explicit", "not_rated"],
    "general-teen": ["general", "teen"],
    general: ["general"],
    teen: ["teen"],
    mature: ["mature"],
    explicit: ["explicit"],
    "mature-explicit": ["mature", "explicit"],
};

const LENGTH_TESTS: Readonly<Record<LengthBucket, (words: number) => boolean>> = {
    all: () => true,
    "under-1k": words => words < 1000,
    "under-5k": words => words < 5000,
    "over-5k": words => words > 5000,
    "over-10k": words => words > 10000,
    "over-30k": words => words > 30000,
    "over-50k": words => words > 50000,
    "over-100k": words => words > 100000,
};

const DAY = 24 * 60 * 60 * 1000;

const TIME_LIMITS: Readonly<Record<TimeRange, number>> = {
    all: Number.POSITIVE_INFINITY,
    week: 7 * DAY,
    month: 31 * DAY,
    "half-year": 183 * DAY,
    year: 366 * DAY,
};

function pairingOf(work: WorkSummary, characterId: string): number | null {
    return work.characters.find(character => character.id === characterId)?.pairing_group ?? null;
}

function paired(work: WorkSummary, first: string, second: string): boolean {
    const group = pairingOf(work, first);

    return group !== null && group === pairingOf(work, second);
}

function hasCharacter(work: WorkSummary, characterId: string): boolean {
    return work.characters.some(character => character.id === characterId);
}

function matchesCharacters(work: WorkSummary, filters: WorkFilters): boolean {
    const [a, b, c, d] = filters.characters;
    const chosen = filters.characters.filter(id => id !== "");

    if (!chosen.every(id => hasCharacter(work, id))) {
        return false;
    }

    if (!filters.pairing) {
        return true;
    }

    const firstPair = a === "" || b === "" || paired(work, a, b);
    const secondPair = c === "" || d === "" || paired(work, c, d);

    return firstPair && secondPair;
}

function excludedByCharacters(work: WorkSummary, filters: WorkFilters): boolean {
    const [a, b] = filters.withoutCharacters;

    if (filters.withoutPairing && a !== "" && b !== "") {
        return paired(work, a, b);
    }

    return filters.withoutCharacters.some(id => id !== "" && hasCharacter(work, id));
}

export function matchesFilters(work: WorkSummary, filters: WorkFilters, now: Date): boolean {
    const genres = [filters.genreA, filters.genreB].filter(genre => genre !== "");

    if (!genres.every(genre => work.genres.includes(genre))) {
        return false;
    }

    if (filters.withoutGenre !== "" && work.genres.includes(filters.withoutGenre)) {
        return false;
    }

    if (!RATINGS_IN_RANGE[filters.rating].includes(work.rating)) {
        return false;
    }

    if (filters.language !== "" && work.language !== filters.language) {
        return false;
    }

    if (!LENGTH_TESTS[filters.length](work.words)) {
        return false;
    }

    if (filters.status !== "all" && isComplete(work) !== (filters.status === "complete")) {
        return false;
    }

    if (now.getTime() - new Date(work.updated_at).getTime() > TIME_LIMITS[filters.time]) {
        return false;
    }

    return matchesCharacters(work, filters) && !excludedByCharacters(work, filters);
}

const SORT_KEYS: Readonly<Record<SortOrder, (work: WorkSummary) => number>> = {
    updated: work => new Date(work.updated_at).getTime(),
    published: work => new Date(work.published_at).getTime(),
    kudos: work => work.kudos,
    bookmarks: work => work.bookmarks,
    hits: work => work.hits,
    words: work => work.words,
};

export function sortWorks<T extends WorkSummary>(works: readonly T[], sort: SortOrder): T[] {
    const key = SORT_KEYS[sort];

    return [...works].sort((a, b) => key(b) - key(a));
}

export function pickOption<T extends string>(
    options: readonly FilterOption<T>[],
    value: string | null,
    fallback: T,
): T {
    return options.find(option => option.value === value)?.value ?? fallback;
}

export function parseFilters(params: URLSearchParams): WorkFilters {
    return {
        sort: pickOption(SORT_OPTIONS, params.get("sort"), DEFAULT_FILTERS.sort),
        time: pickOption(TIME_OPTIONS, params.get("time"), DEFAULT_FILTERS.time),
        rating: pickOption(RATING_RANGE_OPTIONS, params.get("rating"), DEFAULT_FILTERS.rating),
        genreA: params.get("genre_a") ?? "",
        genreB: params.get("genre_b") ?? "",
        language: params.get("language") ?? "",
        length: pickOption(LENGTH_OPTIONS, params.get("length"), DEFAULT_FILTERS.length),
        status: pickOption(STATUS_OPTIONS, params.get("status"), DEFAULT_FILTERS.status),
        characters: [
            params.get("character_a") ?? "",
            params.get("character_b") ?? "",
            params.get("character_c") ?? "",
            params.get("character_d") ?? "",
        ],
        pairing: params.get("pairing") === "1",
        withoutGenre: params.get("without_genre") ?? "",
        withoutCharacters: [params.get("without_character_a") ?? "", params.get("without_character_b") ?? ""],
        withoutPairing: params.get("without_pairing") === "1",
    };
}

export function filtersToParams(filters: WorkFilters): URLSearchParams {
    const entries: [string, string][] = [
        ["sort", filters.sort === DEFAULT_FILTERS.sort ? "" : filters.sort],
        ["time", filters.time === DEFAULT_FILTERS.time ? "" : filters.time],
        ["rating", filters.rating === DEFAULT_FILTERS.rating ? "" : filters.rating],
        ["genre_a", filters.genreA],
        ["genre_b", filters.genreB],
        ["language", filters.language],
        ["length", filters.length === DEFAULT_FILTERS.length ? "" : filters.length],
        ["status", filters.status === DEFAULT_FILTERS.status ? "" : filters.status],
        ["character_a", filters.characters[0]],
        ["character_b", filters.characters[1]],
        ["character_c", filters.characters[2]],
        ["character_d", filters.characters[3]],
        ["pairing", filters.pairing ? "1" : ""],
        ["without_genre", filters.withoutGenre],
        ["without_character_a", filters.withoutCharacters[0]],
        ["without_character_b", filters.withoutCharacters[1]],
        ["without_pairing", filters.withoutPairing ? "1" : ""],
    ];

    return new URLSearchParams(entries.filter(([, value]) => value !== ""));
}

export type FilterChip = {
    key: string;
    label: string;
    without: WorkFilters;
};

function labelOf<T extends string>(options: readonly FilterOption<T>[], value: T): string {
    return options.find(option => option.value === value)?.label ?? value;
}

function withSlot(slots: CharacterSlots, index: number): CharacterSlots {
    const next = [...slots];
    next[index] = "";

    return [next[0], next[1], next[2], next[3]];
}

export function filterChips(filters: WorkFilters, characterName: (id: string) => string): FilterChip[] {
    const chips: FilterChip[] = [];
    const add = (key: string, label: string, without: Partial<WorkFilters>) => {
        chips.push({ key, label, without: { ...filters, ...without } });
    };

    if (filters.time !== DEFAULT_FILTERS.time) {
        add("time", labelOf(TIME_OPTIONS, filters.time), { time: DEFAULT_FILTERS.time });
    }

    if (filters.rating !== DEFAULT_FILTERS.rating) {
        add("rating", labelOf(RATING_RANGE_OPTIONS, filters.rating), { rating: DEFAULT_FILTERS.rating });
    }

    if (filters.genreA !== "") {
        add("genreA", filters.genreA, { genreA: "" });
    }

    if (filters.genreB !== "") {
        add("genreB", filters.genreB, { genreB: "" });
    }

    if (filters.language !== "") {
        add("language", filters.language, { language: "" });
    }

    if (filters.length !== DEFAULT_FILTERS.length) {
        add("length", labelOf(LENGTH_OPTIONS, filters.length), { length: DEFAULT_FILTERS.length });
    }

    if (filters.status !== DEFAULT_FILTERS.status) {
        add("status", labelOf(STATUS_OPTIONS, filters.status), { status: DEFAULT_FILTERS.status });
    }

    for (const [index, id] of filters.characters.entries()) {
        if (id !== "") {
            add(`character${index}`, characterName(id), { characters: withSlot(filters.characters, index) });
        }
    }

    if (filters.pairing) {
        add("pairing", "As a pairing", { pairing: false });
    }

    if (filters.withoutGenre !== "") {
        add("withoutGenre", `Without ${filters.withoutGenre}`, { withoutGenre: "" });
    }

    for (const [index, id] of filters.withoutCharacters.entries()) {
        if (id !== "") {
            const rest: [string, string] =
                index === 0 ? ["", filters.withoutCharacters[1]] : [filters.withoutCharacters[0], ""];
            add(`withoutCharacter${index}`, `Without ${characterName(id)}`, { withoutCharacters: rest });
        }
    }

    if (filters.withoutPairing) {
        add("withoutPairing", "Only leave out the pairing", { withoutPairing: false });
    }

    return chips;
}

export type Facet = {
    value: string;
    label: string;
    count: number;
};

export type FacetGroup = {
    key: FacetKey;
    label: string;
    facets: Facet[];
};

function tally(values: readonly string[]): Facet[] {
    const counts = new Map<string, number>();

    for (const value of values) {
        counts.set(value, (counts.get(value) ?? 0) + 1);
    }

    return [...counts.entries()]
        .map(([value, count]) => ({ value, label: value, count }))
        .sort((a, b) => b.count - a.count || a.label.localeCompare(b.label));
}

export function lengthBucketOf(words: number): LengthBucket {
    if (words < 1000) {
        return "under-1k";
    }

    if (words < 5000) {
        return "under-5k";
    }

    if (words <= 10000) {
        return "over-5k";
    }

    if (words <= 30000) {
        return "over-10k";
    }

    if (words <= 50000) {
        return "over-30k";
    }

    if (words <= 100000) {
        return "over-50k";
    }

    return "over-100k";
}

export type FacetKey = "category" | "language" | "genre" | "status" | "rating" | "length";

const FACETS: readonly { key: FacetKey; label: string }[] = [
    { key: "category", label: "Fandom or universe" },
    { key: "language", label: "Language" },
    { key: "genre", label: "Genre" },
    { key: "status", label: "Status" },
    { key: "rating", label: "Rating" },
    { key: "length", label: "Length" },
];

export const FACET_KEYS: readonly FacetKey[] = FACETS.map(facet => facet.key);

export function facetValues(work: WorkSummary, key: FacetKey): string[] {
    switch (key) {
        case "category":
            return work.categories.map(category => category.name);
        case "language":
            return [work.language];
        case "genre":
            return work.genres;
        case "status":
            return [isComplete(work) ? "Complete" : "In progress"];
        case "rating":
            return [RATING_LABELS[work.rating]];
        case "length":
            return [LENGTH_OPTIONS.find(option => option.value === lengthBucketOf(work.words))?.label ?? ""];
    }
}

export function matchesFacets(work: WorkSummary, narrow: ReadonlyMap<FacetKey, string>): boolean {
    return [...narrow.entries()].every(([key, value]) => facetValues(work, key).includes(value));
}

export function facetGroups(works: readonly WorkSummary[]): FacetGroup[] {
    return FACETS.map(facet => ({
        key: facet.key,
        label: facet.label,
        facets: tally(works.flatMap(work => facetValues(work, facet.key))),
    }));
}
