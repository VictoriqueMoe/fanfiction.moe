import {
    parseTags,
    type PickedCategory,
    type PickedCharacter,
    type PickedInspiration,
    type PickedPairing,
    type WorkKind,
} from "./posting";
import type { ArchiveWarning, Rating, WorkStatus, WorkVisibility } from "../types/api";

export type StoryForm = {
    kind: WorkKind;
    categories: PickedCategory[];
    universe: PickedCategory | null;
    characters: PickedCharacter[];
    pairings: PickedPairing[];
    title: string;
    summary: string;
    notes: string;
    rating: Rating | "";
    warnings: ArchiveWarning[];
    genres: string[];
    tags: string[];
    language: string;
    status: Exclude<WorkStatus, "draft">;
    isOneshot: boolean;
    visibility: WorkVisibility;
    allowDownload: boolean;
    anonymous: boolean;
    coverCaption: string;
    inspiredBy: PickedInspiration[];
    chapterTitle: string;
    body: string;
    chapterNotesBefore: string;
    chapterNotesAfter: string;
};

export const EMPTY_STORY_FORM: StoryForm = {
    kind: "fan",
    categories: [],
    universe: null,
    characters: [],
    pairings: [],
    title: "",
    summary: "",
    notes: "",
    rating: "",
    warnings: [],
    genres: [],
    tags: [],
    language: "en",
    status: "in_progress",
    isOneshot: false,
    visibility: "public",
    allowDownload: false,
    anonymous: false,
    coverCaption: "",
    inspiredBy: [],
    chapterTitle: "",
    body: "",
    chapterNotesBefore: "",
    chapterNotesAfter: "",
};

function isRecord(value: unknown): value is Record<string, unknown> {
    return typeof value === "object" && value !== null && !Array.isArray(value);
}

export function parseStoryDraft(raw: string | null): StoryForm | null {
    if (raw === null) {
        return null;
    }

    let parsed: unknown;
    try {
        parsed = JSON.parse(raw);
    } catch {
        return null;
    }

    if (!isRecord(parsed) || typeof parsed.title !== "string" || typeof parsed.body !== "string") {
        return null;
    }

    const { tags } = parsed;

    return {
        ...EMPTY_STORY_FORM,
        ...(parsed as Partial<StoryForm>),
        tags:
            typeof tags === "string"
                ? parseTags(tags)
                : Array.isArray(tags)
                  ? tags.filter((tag: unknown): tag is string => typeof tag === "string")
                  : [],
    };
}

export function isResumable(draft: StoryForm | null): draft is StoryForm {
    return draft !== null && draft.title.trim() !== "";
}
