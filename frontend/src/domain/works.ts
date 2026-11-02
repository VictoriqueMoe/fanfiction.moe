import type {
    ArchiveWarning,
    ChapterSummary,
    Language,
    Rating,
    UserResponse,
    WorkCharacter,
    WorkSummary,
} from "../types/api";

export const RATING_LABELS: Readonly<Record<Rating, string>> = {
    general: "General audiences",
    teen: "Teen and up",
    mature: "Mature",
    explicit: "Explicit",
    not_rated: "Not rated",
};

export const RATING_SHORT: Readonly<Record<Rating, string>> = {
    general: "G",
    teen: "T",
    mature: "M",
    explicit: "E",
    not_rated: "NR",
};

export const WARNING_LABELS: Readonly<Record<ArchiveWarning, string>> = {
    none_apply: "No archive warnings apply",
    choose_not_to_use: "Creator chose not to use archive warnings",
    graphic_violence: "Graphic depictions of violence",
    major_character_death: "Major character death",
    non_con: "Rape or non-con",
    underage: "Underage sex",
};

export const RATINGS: readonly Rating[] = ["general", "teen", "mature", "explicit", "not_rated"];

export const WARNINGS: readonly ArchiveWarning[] = [
    "none_apply",
    "choose_not_to_use",
    "graphic_violence",
    "major_character_death",
    "non_con",
    "underage",
];

export const GENRES: readonly string[] = [
    "Adventure",
    "Angst",
    "Crime",
    "Drama",
    "Family",
    "Fantasy",
    "Friendship",
    "General",
    "Horror",
    "Humour",
    "Hurt/Comfort",
    "Mystery",
    "Parody",
    "Poetry",
    "Romance",
    "Sci-Fi",
    "Spiritual",
    "Supernatural",
    "Suspense",
    "Tragedy",
    "Western",
];

export const MAX_GENRES = 2;

export const MAX_TAGS = 10;

export const MAX_WORK_CHARACTERS = 4;

export const MAX_WORK_CATEGORIES = 2;

export const countFormat = new Intl.NumberFormat("en-GB");

export type CharacterGroup = {
    pairing: boolean;
    characters: WorkCharacter[];
};

export function characterGroups(characters: readonly WorkCharacter[]): CharacterGroup[] {
    const pairings = new Map<number, WorkCharacter[]>();
    const single: WorkCharacter[] = [];

    for (const character of characters) {
        if (character.pairing_group === null) {
            single.push(character);
            continue;
        }

        const group = pairings.get(character.pairing_group) ?? [];
        group.push(character);
        pairings.set(character.pairing_group, group);
    }

    const paired = [...pairings.entries()]
        .sort(([a], [b]) => a - b)
        .map(([, members]): CharacterGroup => ({ pairing: members.length > 1, characters: members }));

    return [...paired, ...single.map((character): CharacterGroup => ({ pairing: false, characters: [character] }))];
}

export function storyHref(workId: string): string {
    return `/stories/${workId}`;
}

export function chapterHref(workId: string, number: number): string {
    return `${storyHref(workId)}/chapters/${number}`;
}

export function chapterLabel(chapter: Pick<ChapterSummary, "chapter_number" | "title">): string {
    return chapter.title === "" ? `Chapter ${chapter.chapter_number}` : `${chapter.chapter_number}. ${chapter.title}`;
}

export function authorName(author: Pick<UserResponse, "username" | "display_name">): string {
    return author.display_name === "" ? author.username : author.display_name;
}

export function languageName(code: string, languages: readonly Language[]): string {
    return languages.find(language => language.code === code)?.name ?? code;
}

export function categoryHref(category: { id: string; kind: string }): string {
    return category.kind === "universe" ? `/universes/${category.id}/stories` : `/categories/${category.id}`;
}

export function tagHref(tag: string): string {
    return `/search?tag=${encodeURIComponent(tag)}`;
}

export function isComplete(work: Pick<WorkSummary, "status">): boolean {
    return work.status === "complete";
}

export function chapterProgress(work: Pick<WorkSummary, "chapter_count" | "status">): string {
    const expected = isComplete(work) ? String(work.chapter_count) : "?";

    return `${work.chapter_count}/${expected}`;
}

export function workState(work: Pick<WorkSummary, "status">): string {
    if (work.status === "draft") {
        return "Draft";
    }

    return isComplete(work) ? "Complete" : "In progress";
}

export function hasRealWarnings(warnings: readonly ArchiveWarning[]): boolean {
    return warnings.some(warning => warning !== "none_apply");
}

const dateFormat = new Intl.DateTimeFormat("en-GB", { day: "numeric", month: "short", year: "numeric" });

export function formatDate(iso: string): string {
    return dateFormat.format(new Date(iso));
}
