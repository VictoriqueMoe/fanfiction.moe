import type {
    ArchiveWarning,
    ChapterSummary,
    Language,
    PairingKind,
    Rating,
    ReadingState,
    UserResponse,
    WorkCharacter,
    WorkDetail,
    WorkPairing,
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

export const RATING_STAMPS: Readonly<Record<Rating, readonly [string, string]>> = {
    general: ["ALL", "AGES"],
    teen: ["TEEN", "13+"],
    mature: ["MATURE", "17+"],
    explicit: ["ADULT", "18+"],
    not_rated: ["NOT", "RATED"],
};

export const COVER_TONES = 8;

const MINUTE = 60 * 1000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

export function coverTone(id: string): number {
    let hash = 0;
    for (const char of id) {
        hash = (hash * 31 + char.charCodeAt(0)) % 1_000_003;
    }

    return (hash % COVER_TONES) + 1;
}

export function timeAgo(iso: string, now: Date): string {
    const elapsed = now.getTime() - new Date(iso).getTime();

    if (elapsed < HOUR) {
        const minutes = Math.max(1, Math.round(elapsed / MINUTE));
        return minutes === 1 ? "a minute ago" : `${minutes} minutes ago`;
    }

    if (elapsed < DAY) {
        const hours = Math.round(elapsed / HOUR);
        return hours === 1 ? "an hour ago" : `${hours} hours ago`;
    }

    const days = Math.round(elapsed / DAY);
    if (days === 1) {
        return "yesterday";
    }

    return days < 7 ? `${days} days ago` : formatDate(iso);
}

export function lengthLine(work: Pick<WorkSummary, "word_count" | "chapter_count" | "status" | "is_oneshot">): string {
    const words = `${countFormat.format(work.word_count)} words`;

    if (work.is_oneshot) {
        return `${words}, one-shot`;
    }

    if (isComplete(work)) {
        return `${words}, finished in ${work.chapter_count}`;
    }

    return work.chapter_count === 1 ? `${words}, 1 chapter so far` : `${words}, ${work.chapter_count} chapters so far`;
}

export type ChapterMark = "read" | "current" | "unread";

export function readingOf(work: Pick<WorkDetail, "reading_progress" | "read_through">): ReadingState {
    return { chapter_number: work.reading_progress, read_through: work.read_through };
}

export function chapterMark(chapterNumber: number, reading: ReadingState): ChapterMark {
    if (chapterNumber <= reading.read_through) {
        return "read";
    }

    return chapterNumber === reading.chapter_number ? "current" : "unread";
}

export function finishedReading(reading: ReadingState, chapterCount: number): boolean {
    return chapterCount > 0 && reading.read_through >= chapterCount;
}

export function chapterToRead(reading: ReadingState, chapterCount: number): number {
    const next = reading.chapter_number > reading.read_through ? reading.chapter_number : reading.read_through + 1;

    return Math.max(1, Math.min(next, chapterCount));
}

export function readingMark(reading: ReadingState | undefined, chapterCount: number): string | null {
    if (reading === undefined || reading.chapter_number === 0) {
        return null;
    }

    if (finishedReading(reading, chapterCount)) {
        return "Read";
    }

    return reading.read_through === 0 ? "Started" : `Read ${reading.read_through} of ${chapterCount} chapters`;
}

const WORDS_PER_MINUTE = 250;

export function timeLeftInChapter(words: number, fractionRead: number): string {
    const minutes = Math.ceil((words * (1 - fractionRead)) / WORDS_PER_MINUTE);

    if (minutes <= 0) {
        return "the end of this chapter";
    }

    return minutes === 1 ? "about a minute left in this chapter" : `about ${minutes} minutes left in this chapter`;
}

export type ReadingPlace = {
    label: string;
    percent: number;
};

export function readingPlace(chapter: number, work: Pick<WorkSummary, "chapter_count" | "status">): ReadingPlace {
    const total = Math.max(work.chapter_count, chapter);
    const label = isComplete(work) ? `Chapter ${chapter} of ${total}` : `Chapter ${chapter} of ${total} so far`;

    return { label, percent: Math.round((chapter / total) * 100) };
}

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

export const MAX_TAGS = 200;
export const MAX_TAG_LENGTH = 120;

export const MAX_WORK_CHARACTERS = 20;

export const MAX_CHAPTER_NOTES_LENGTH = 5000;

export const MAX_WORK_CATEGORIES = 2;
export const MAX_INSPIRATIONS = 5;

export const DEFAULT_LANGUAGE = "en";

export const countFormat = new Intl.NumberFormat("en-GB");

export function counted(count: number, one: string, many: string): string {
    return `${countFormat.format(count)} ${count === 1 ? one : many}`;
}

export function hiddenByFilters(hidden: number): string {
    return `${countFormat.format(hidden)} hidden due to filters`;
}

export function countedWithHidden(count: number, hidden: number, one: string, many: string): string {
    if (hidden === 0) {
        return counted(count, one, many);
    }

    return `${counted(count, one, many)} and ${hiddenByFilters(hidden)}`;
}

export type CharacterGroup = {
    pairing: PairingKind | null;
    side: boolean;
    characters: WorkCharacter[];
};

export type CastSection = {
    label: string;
    groups: CharacterGroup[];
};

export const PAIRING_JOINERS: Record<PairingKind, string> = {
    romantic: " × ",
    platonic: " & ",
    other: " + ",
};

export function characterGroups(
    characters: readonly WorkCharacter[],
    pairings: readonly WorkPairing[],
): CharacterGroup[] {
    return castSections(characters, pairings).flatMap(section => section.groups);
}

export function castSections(characters: readonly WorkCharacter[], pairings: readonly WorkPairing[]): CastSection[] {
    const byId = new Map(characters.map(character => [character.id, character]));
    const paired = new Set<string>();

    const groups = pairings.flatMap((pairing): CharacterGroup[] => {
        const members = pairing.character_ids.flatMap(id => byId.get(id) ?? []);
        if (members.length < 2) {
            return [];
        }

        for (const member of members) {
            paired.add(member.id);
        }

        return [{ pairing: pairing.kind, side: pairing.side, characters: members }];
    });

    const single = characters
        .filter(character => !paired.has(character.id))
        .map((character): CharacterGroup => ({ pairing: null, side: false, characters: [character] }));

    const main = groups.filter(group => !group.side);

    const sections: CastSection[] = [
        { label: "Characters", groups: single },
        { label: "Ships", groups: main.filter(group => group.pairing === "romantic") },
        { label: "Platonic", groups: main.filter(group => group.pairing === "platonic") },
        { label: "Other", groups: main.filter(group => group.pairing === "other") },
        { label: "Side", groups: groups.filter(group => group.side) },
    ];

    return sections.filter(section => section.groups.length > 0);
}

export function storyHref(workId: string): string {
    return `/stories/${workId}`;
}

export function chapterHref(workId: string, number: number): string {
    return `${storyHref(workId)}/chapters/${number}`;
}

export function entireStoryHref(workId: string): string {
    return `${chapterHref(workId, 1)}?view=entire`;
}

export function chapterTitle(chapter: Pick<ChapterSummary, "chapter_number" | "title">): string {
    return chapter.title === "" ? `Chapter ${chapter.chapter_number}` : chapter.title;
}

export function chapterLabel(chapter: Pick<ChapterSummary, "chapter_number" | "title">): string {
    return chapter.title === "" ? `Chapter ${chapter.chapter_number}` : `${chapter.chapter_number}. ${chapter.title}`;
}

export function authorName(author: Pick<UserResponse, "username" | "display_name">): string {
    return author.display_name === "" ? author.username : author.display_name;
}

export const ANONYMOUS_WRITER = "Anonymous";

export function writerName(story: { author?: Pick<UserResponse, "username" | "display_name"> }): string {
    return story.author === undefined ? ANONYMOUS_WRITER : authorName(story.author);
}

export function languageName(code: string, languages: readonly Language[]): string {
    return languages.find(language => language.code === code)?.name ?? code;
}

export function browserLanguage(languages: readonly Language[], preferred: readonly string[]): string {
    for (const tag of preferred) {
        const code = tag.toLowerCase().split("-")[0];

        if (languages.some(language => language.code === code)) {
            return code;
        }
    }

    return DEFAULT_LANGUAGE;
}

export function storyLanguagesFrom(stored: string | null): string[] {
    return (stored ?? "").split(",").filter(code => code !== "");
}

export function categoryHref(category: { id: string; kind: string }): string {
    return category.kind === "universe" ? `/universes/${category.id}/stories` : `/categories/${category.id}`;
}

export function castHref(category: { id: string; kind: string }): string {
    return category.kind === "universe"
        ? `/universes/${category.id}/characters`
        : `/categories/${category.id}/characters`;
}

export function tagHref(tag: string): string {
    return `/search?tag=${encodeURIComponent(tag)}`;
}

export type DropSide = "before" | "after";

export function droppedPlace(from: number, onto: number, side: DropSide, offset: number): number | null {
    const insert = side === "after" ? onto + 1 : onto;
    const final = insert > from ? insert - 1 : insert;

    return final === from ? null : offset + final + 1;
}

export function genreHref(genre: string): string {
    return `/search?genre=${encodeURIComponent(genre)}`;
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
