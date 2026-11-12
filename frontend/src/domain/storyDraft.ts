import type { PickedCategory, PickedCharacter, PickedInspiration, PickedPairing, WorkKind } from "./posting";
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
    tags: string;
    language: string;
    status: Exclude<WorkStatus, "draft">;
    isOneshot: boolean;
    visibility: WorkVisibility;
    allowDownload: boolean;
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
    tags: "",
    language: "en",
    status: "in_progress",
    isOneshot: false,
    visibility: "public",
    allowDownload: false,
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

    return { ...EMPTY_STORY_FORM, ...(parsed as Partial<StoryForm>) };
}

export function isResumable(draft: StoryForm | null): draft is StoryForm {
    return draft !== null && draft.title.trim() !== "";
}
