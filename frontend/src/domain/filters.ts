import type { PairingKind, Rating, SortDirection, WorkFacets } from "../types/api";
import type { SessionUser } from "../types/app";
import { isUnderEighteen } from "./profile";
import { RATING_LABELS } from "./works";

export type SortOrder = "updated" | "published" | "hits" | "words";

export type TimeRange = "all" | "week" | "month" | "half-year" | "year";

export type RatingRange =
    | "all"
    | "general-teen"
    | "general"
    | "teen"
    | "mature"
    | "explicit"
    | "mature-explicit"
    | "not_rated";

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

export type PairingKindFilter = "" | PairingKind;

export type WorkFilters = {
    sort: SortOrder;
    direction: SortDirection;
    time: TimeRange;
    rating: RatingRange;
    genreA: string;
    genreB: string;
    language: string;
    length: LengthBucket;
    status: StatusFilter;
    characters: CharacterSlots;
    pairing: boolean;
    pairingKind: PairingKindFilter;
    mainPairing: boolean;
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
    direction: "desc",
    time: "all",
    rating: "general-teen",
    genreA: "",
    genreB: "",
    language: "",
    length: "all",
    status: "all",
    characters: ["", "", "", ""],
    pairing: false,
    pairingKind: "",
    mainPairing: false,
    withoutGenre: "",
    withoutCharacters: ["", ""],
    withoutPairing: false,
};

export function readerDefaults(reader: SessionUser | null, now: Date): WorkFilters {
    if (reader === null || isUnderEighteen(reader.private.dob ?? "", now)) {
        return DEFAULT_FILTERS;
    }

    return { ...DEFAULT_FILTERS, rating: "all" };
}

export const PAIRING_KIND_OPTIONS: readonly FilterOption<PairingKindFilter>[] = [
    { value: "", label: "Any kind" },
    { value: "romantic", label: "Romantic (×)" },
    { value: "platonic", label: "Platonic (&)" },
    { value: "other", label: "Other (+)" },
];

export const SORT_OPTIONS: readonly FilterOption<SortOrder>[] = [
    { value: "updated", label: "Last updated" },
    { value: "published", label: "Date published" },
    { value: "hits", label: "Hits" },
    { value: "words", label: "Length" },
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
    { value: "not_rated", label: "Not rated only" },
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

export const PAGE_SIZE = 20;

const languageList = new Intl.ListFormat("en-GB", { type: "conjunction" });

export function pickOption<T extends string>(
    options: readonly FilterOption<T>[],
    value: string | null,
    fallback: T,
): T {
    return options.find(option => option.value === value)?.value ?? fallback;
}

export function parseFilters(params: URLSearchParams, defaults: WorkFilters = DEFAULT_FILTERS): WorkFilters {
    return {
        sort: pickOption(SORT_OPTIONS, params.get("sort"), DEFAULT_FILTERS.sort),
        direction: params.get("dir") === "asc" ? "asc" : DEFAULT_FILTERS.direction,
        time: pickOption(TIME_OPTIONS, params.get("time"), DEFAULT_FILTERS.time),
        rating: pickOption(RATING_RANGE_OPTIONS, params.get("rating"), defaults.rating),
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
        pairingKind: pickOption(PAIRING_KIND_OPTIONS, params.get("pairing_kind"), DEFAULT_FILTERS.pairingKind),
        mainPairing: params.get("main_pairing") === "1",
        withoutGenre: params.get("without_genre") ?? "",
        withoutCharacters: [params.get("without_character_a") ?? "", params.get("without_character_b") ?? ""],
        withoutPairing: params.get("without_pairing") === "1",
    };
}

export function filtersToParams(filters: WorkFilters, defaults: WorkFilters = DEFAULT_FILTERS): URLSearchParams {
    const entries: [string, string][] = [
        ["sort", filters.sort === DEFAULT_FILTERS.sort ? "" : filters.sort],
        ["dir", filters.direction === DEFAULT_FILTERS.direction ? "" : filters.direction],
        ["time", filters.time === DEFAULT_FILTERS.time ? "" : filters.time],
        ["rating", filters.rating === defaults.rating ? "" : filters.rating],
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
        ["pairing_kind", filters.pairingKind],
        ["main_pairing", filters.mainPairing ? "1" : ""],
        ["without_genre", filters.withoutGenre],
        ["without_character_a", filters.withoutCharacters[0]],
        ["without_character_b", filters.withoutCharacters[1]],
        ["without_pairing", filters.withoutPairing ? "1" : ""],
    ];

    return new URLSearchParams(entries.filter(([, value]) => value !== ""));
}

export type WorkQuery = {
    filters: WorkFilters;
    page: number;
    pageSize?: number;
    categoryId?: string;
    noFandom?: boolean;
    query?: string;
    search?: string;
    tag?: string;
    facets?: boolean;
    hidden?: boolean;
};

export function pageFrom(params: URLSearchParams, name = "page"): number {
    const page = Number.parseInt(params.get(name) ?? "1", 10);

    return Number.isFinite(page) && page > 0 ? page : 1;
}

export function toApiQuery(request: WorkQuery): string {
    const { filters } = request;
    const entries: [string, string][] = [
        [
            "sort",
            request.query !== undefined && request.query !== "" && filters.sort === "updated"
                ? "relevance"
                : filters.sort,
        ],
        ["dir", filters.direction === DEFAULT_FILTERS.direction ? "" : filters.direction],
        ["rating", filters.rating],
        ["time", filters.time === "all" ? "" : filters.time],
        ["length", filters.length === "all" ? "" : filters.length],
        ["status", filters.status === "all" ? "" : filters.status],
        ["language", filters.language],
        ["genre_a", filters.genreA],
        ["genre_b", filters.genreB],
        ["without_genre", filters.withoutGenre],
        ["char_a", filters.characters[0]],
        ["char_b", filters.characters[1]],
        ["char_c", filters.characters[2]],
        ["char_d", filters.characters[3]],
        ["pairing", filters.pairing ? "1" : ""],
        ["pairing_kind", filters.pairingKind],
        ["main_pairing", filters.mainPairing ? "1" : ""],
        ["without_a", filters.withoutCharacters[0]],
        ["without_b", filters.withoutCharacters[1]],
        ["without_pairing", filters.withoutPairing ? "1" : ""],
        ["category", request.categoryId ?? ""],
        ["no_fandom", request.noFandom === true ? "1" : ""],
        ["q", request.query ?? ""],
        ["search", request.search ?? ""],
        ["tag", request.tag ?? ""],
        ["facets", request.facets === true ? "1" : ""],
        ["hidden", request.hidden === true ? "1" : ""],
        ["limit", String(request.pageSize ?? PAGE_SIZE)],
        ["offset", String((request.page - 1) * (request.pageSize ?? PAGE_SIZE))],
    ];

    return new URLSearchParams(entries.filter(([, value]) => value !== "")).toString();
}

export function isFiltered(filters: WorkFilters): boolean {
    return filterChips(filters, String, String).length > 0;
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

export function filterChips(
    filters: WorkFilters,
    characterName: (id: string) => string,
    languageLabel: (code: string) => string,
    defaults: WorkFilters = DEFAULT_FILTERS,
): FilterChip[] {
    const chips: FilterChip[] = [];
    const add = (key: string, label: string, without: Partial<WorkFilters>) => {
        chips.push({ key, label, without: { ...filters, ...without } });
    };

    if (filters.time !== DEFAULT_FILTERS.time) {
        add("time", labelOf(TIME_OPTIONS, filters.time), { time: DEFAULT_FILTERS.time });
    }

    if (filters.rating !== defaults.rating) {
        add("rating", labelOf(RATING_RANGE_OPTIONS, filters.rating), { rating: defaults.rating });
    }

    if (filters.genreA !== "") {
        add("genreA", filters.genreA, { genreA: "" });
    }

    if (filters.genreB !== "") {
        add("genreB", filters.genreB, { genreB: "" });
    }

    if (filters.language !== "") {
        add("language", languageLabel(filters.language), { language: "" });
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
        add("pairing", "In a relationship", { pairing: false, pairingKind: "", mainPairing: false });

        if (filters.pairingKind !== "") {
            add("pairingKind", labelOf(PAIRING_KIND_OPTIONS, filters.pairingKind), { pairingKind: "" });
        }

        if (filters.mainPairing) {
            add("mainPairing", "Main relationship only", { mainPairing: false });
        }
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
        add("withoutPairing", "Only leave out the relationship", { withoutPairing: false });
    }

    return chips;
}

export type FacetKey = "category" | "language" | "genre" | "status" | "rating" | "length";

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

export type FacetLabels = {
    category: (id: string) => string;
    language: (code: string) => string;
};

const FACETS: readonly { key: FacetKey; label: string }[] = [
    { key: "category", label: "Fandom or universe" },
    { key: "language", label: "Language" },
    { key: "genre", label: "Genre" },
    { key: "status", label: "Status" },
    { key: "rating", label: "Rating" },
    { key: "length", label: "Length" },
];

export const FACET_KEYS: readonly FacetKey[] = FACETS.map(facet => facet.key);

const STATUS_FACETS: Readonly<Record<string, StatusFilter>> = {
    complete: "complete",
    in_progress: "in-progress",
};

function facetLabel(key: FacetKey, value: string, labels: FacetLabels): string {
    switch (key) {
        case "category":
            return labels.category(value);
        case "language":
            return labels.language(value);
        case "genre":
            return value;
        case "status":
            return labelOf(STATUS_OPTIONS, STATUS_FACETS[value] ?? "all");
        case "rating":
            return RATING_LABELS[value as Rating];
        case "length":
            return labelOf(LENGTH_OPTIONS, value as LengthBucket);
    }
}

export function facetGroups(facets: WorkFacets, labels: FacetLabels): FacetGroup[] {
    return FACETS.map(facet => ({
        key: facet.key,
        label: facet.label,
        facets: Object.entries(facets[facet.key])
            .map(([value, count]) => ({ value, label: facetLabel(facet.key, value, labels), count }))
            .sort((a, b) => b.count - a.count || a.label.localeCompare(b.label)),
    }));
}

export type Narrowing = {
    filters: WorkFilters;
    categoryId?: string;
};

export function narrowBy(narrow: ReadonlyMap<FacetKey, string>): Narrowing {
    let filters = DEFAULT_FILTERS;
    let categoryId: string | undefined;

    for (const [key, value] of narrow) {
        switch (key) {
            case "category":
                categoryId = value;
                break;
            case "language":
                filters = { ...filters, language: value };
                break;
            case "genre":
                filters = { ...filters, genreA: value };
                break;
            case "status":
                filters = { ...filters, status: STATUS_FACETS[value] ?? "all" };
                break;
            case "rating":
                filters = { ...filters, rating: pickOption(RATING_RANGE_OPTIONS, value, DEFAULT_FILTERS.rating) };
                break;
            case "length":
                filters = { ...filters, length: pickOption(LENGTH_OPTIONS, value, DEFAULT_FILTERS.length) };
                break;
        }
    }

    return { filters: narrow.has("rating") ? filters : { ...filters, rating: "all" }, categoryId };
}

export function hiddenReasons(
    reader: SessionUser | null,
    filters: WorkFilters,
    defaults: WorkFilters,
    shownLanguages: readonly string[],
): string[] {
    const reasons: string[] = [];

    if (filters.rating !== "all" && filters.rating === defaults.rating) {
        reasons.push(
            reader === null
                ? "Stories rated Mature, Explicit or Not rated are hidden because you are not logged in. Choose All ratings in the Request slip to see them."
                : "Stories rated Mature, Explicit or Not rated are hidden because you are under 18.",
        );
    }

    if (filters.rating !== "all" && filters.rating !== defaults.rating) {
        reasons.push(`Your Request slip is set to ${labelOf(RATING_RANGE_OPTIONS, filters.rating)}.`);
    }

    if (reader?.private.hide_mature === true) {
        reasons.push(
            "Mature and Explicit stories are hidden because Hide Mature and Explicit stories is on in your profile.",
        );
    }

    if (shownLanguages.length > 0) {
        reasons.push(
            `Stories in other languages are hidden because you only show stories in ${languageList.format(shownLanguages)}.`,
        );
    }

    return reasons;
}
