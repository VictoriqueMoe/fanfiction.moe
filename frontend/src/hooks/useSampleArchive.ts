import {
    type FacetKey,
    filterChips,
    matchesFacets,
    matchesFilters,
    sortWorks,
    type WorkFilters,
} from "../domain/filters";
import { matchByName } from "../domain/lookup";
import {
    SAMPLE_CATEGORIES,
    SAMPLE_CHARACTERS,
    SAMPLE_MEDIA_TYPES,
    SAMPLE_NOW,
    SAMPLE_UNIVERSES,
} from "../domain/sample/archive";
import { SAMPLE_CHAPTERS, SAMPLE_COMMENTS, SAMPLE_WORKS } from "../domain/sample/works";
import type {
    Category,
    Chapter,
    Character,
    MediaType,
    Universe,
    WorkComment,
    WorkDetail,
    WorkSummary,
} from "../types/api";

export type SampleWork = {
    work: WorkDetail;
    chapters: readonly Chapter[];
    comments: readonly WorkComment[];
    inspired: readonly WorkSummary[];
};

export type SampleCategory = {
    category: Category;
    mediaType: MediaType | null;
    characters: readonly Character[];
};

export type SampleUniverse = {
    universe: Universe;
    category: Category;
    characters: readonly Character[];
    works: readonly WorkSummary[];
};

export type SampleCharacter = {
    character: Character;
    category: Category;
    works: readonly WorkSummary[];
};

export type CategoryWorks = {
    works: readonly WorkSummary[];
    count: number;
    total: number;
    filtered: boolean;
};

function inCategory(work: WorkSummary, categoryId: string): boolean {
    return work.categories.some(category => category.id === categoryId);
}

export function useSampleMediaTypes(): readonly MediaType[] {
    return SAMPLE_MEDIA_TYPES;
}

export function useSampleMediaType(slug: string | undefined): {
    mediaType: MediaType;
    categories: readonly Category[];
} | null {
    const mediaType = SAMPLE_MEDIA_TYPES.find(candidate => candidate.slug === slug);

    if (mediaType === undefined) {
        return null;
    }

    const categories = SAMPLE_CATEGORIES.filter(category => category.media_type === slug).toSorted((a, b) =>
        a.name.localeCompare(b.name),
    );

    return { mediaType, categories };
}

export const SAMPLE_CURRENT_USER = "marginalia_moth";

export function useSampleUniverses(owner?: string): readonly Category[] {
    return SAMPLE_CATEGORIES.filter(
        category => category.kind === "universe" && (owner === undefined || category.owner === owner),
    );
}

export function useSampleCategory(id: string | undefined): SampleCategory | null {
    const category = SAMPLE_CATEGORIES.find(candidate => candidate.id === id);

    if (category === undefined) {
        return null;
    }

    return {
        category,
        mediaType: SAMPLE_MEDIA_TYPES.find(mediaType => mediaType.slug === category.media_type) ?? null,
        characters: SAMPLE_CHARACTERS.filter(character => character.category_id === category.id),
    };
}

export function useSampleCategoryWorks(categoryId: string, filters: WorkFilters): CategoryWorks {
    const total = SAMPLE_CATEGORIES.find(category => category.id === categoryId)?.work_count ?? 0;
    const matching = SAMPLE_WORKS.filter(
        work => inCategory(work, categoryId) && matchesFilters(work, filters, SAMPLE_NOW),
    );
    const filtered = filterChips(filters, String).length > 0;

    return {
        works: sortWorks(matching, filters.sort),
        count: filtered ? matching.length : total,
        total,
        filtered,
    };
}

export function useSampleRecentWorks(): readonly WorkSummary[] {
    return sortWorks(SAMPLE_WORKS, "updated").slice(0, 4);
}

export type SampleSearch = {
    found: readonly WorkSummary[];
    shown: readonly WorkSummary[];
};

export function useSampleSearch(query: string, tag: string, narrow: ReadonlyMap<FacetKey, string>): SampleSearch {
    const needle = query.trim().toLocaleLowerCase("en-GB");

    const found = sortWorks(
        SAMPLE_WORKS.filter(work => {
            if (tag !== "" && !work.tags.includes(tag)) {
                return false;
            }

            if (needle === "") {
                return tag !== "";
            }

            const haystack = [work.title, work.summary, ...work.categories.map(category => category.name)]
                .join(" ")
                .toLocaleLowerCase("en-GB");

            return haystack.includes(needle);
        }),
        "updated",
    );

    return { found, shown: found.filter(work => matchesFacets(work, narrow)) };
}

export function useSampleWork(id: string | undefined): SampleWork | null {
    const work = SAMPLE_WORKS.find(candidate => candidate.id === id);

    if (work === undefined) {
        return null;
    }

    return {
        work,
        chapters: SAMPLE_CHAPTERS[work.id] ?? [],
        comments: SAMPLE_COMMENTS[work.id] ?? [],
        inspired: SAMPLE_WORKS.filter(candidate => candidate.inspired_by?.id === work.id),
    };
}

export function useSampleUniverse(id: string | undefined): SampleUniverse | null {
    const universe = SAMPLE_UNIVERSES.find(candidate => candidate.id === id);
    const category = SAMPLE_CATEGORIES.find(candidate => candidate.id === id);

    if (universe === undefined || category === undefined) {
        return null;
    }

    return {
        universe,
        category,
        characters: SAMPLE_CHARACTERS.filter(character => character.category_id === category.id),
        works: sortWorks(
            SAMPLE_WORKS.filter(work => inCategory(work, category.id)),
            "updated",
        ),
    };
}

export function useSampleCharacter(id: string | undefined): SampleCharacter | null {
    const character = SAMPLE_CHARACTERS.find(candidate => candidate.id === id);
    const category = SAMPLE_CATEGORIES.find(candidate => candidate.id === character?.category_id);

    if (character === undefined || category === undefined) {
        return null;
    }

    return {
        character,
        category,
        works: SAMPLE_WORKS.filter(work => work.characters.some(candidate => candidate.id === character.id)),
    };
}

export type ArchiveLookup = {
    categories: (query: string) => readonly Category[];
    characters: (query: string, categoryIds: readonly string[]) => readonly Character[];
    works: (query: string) => readonly WorkSummary[];
    mediaTypes: readonly MediaType[];
};

export function useSampleLookup(): ArchiveLookup {
    return {
        categories: query => matchByName(query, SAMPLE_CATEGORIES),
        characters: (query, categoryIds) => {
            const cast = SAMPLE_CHARACTERS.filter(character => categoryIds.includes(character.category_id));

            return query === "" ? cast.toSorted((a, b) => a.name.localeCompare(b.name)) : matchByName(query, cast);
        },
        works: query =>
            matchByName(
                query,
                SAMPLE_WORKS.map(work => ({ ...work, name: work.title, aliases: [] })),
            ),
        mediaTypes: SAMPLE_MEDIA_TYPES,
    };
}
