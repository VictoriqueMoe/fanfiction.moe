import type { WorkSummary } from "../../types/api";

export function makeWorkSummary(overrides: Partial<WorkSummary> = {}): WorkSummary {
    return {
        id: "5d1c2b3a-4e5f-4a6b-8c7d-9e0f1a2b3c4d",
        author: { id: "0b6c7f1e-6f3a-4d2b-9c1e-3a5b7d9f1a3c", username: "victorique", display_name: "Victorique" },
        anonymous: false,
        title: "The Library at the Top of the Tower",
        summary: "A mystery in the botanical garden.",
        rating: "teen",
        warnings: ["none_apply"],
        language: "en",
        status: "in_progress",
        is_oneshot: false,
        visibility: "public",
        categories: [{ id: "c-gosick", name: "GOSICK", kind: "media" }],
        characters: [],
        pairings: [],
        genres: ["Mystery"],
        tags: [],
        word_count: 12000,
        chapter_count: 3,
        view_count: 100,
        comment_count: 2,
        kudos_count: 4,
        bookmark_count: 1,
        published_at: "2026-10-01T00:00:00Z",
        created_at: "2026-10-01T00:00:00Z",
        updated_at: "2026-10-30T00:00:00Z",
        edited_at: "2026-10-30T00:00:00Z",
        ...overrides,
    };
}
