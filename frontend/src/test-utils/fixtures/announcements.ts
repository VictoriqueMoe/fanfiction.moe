import type { Announcement } from "../../types/api";

export function makeAnnouncement(overrides: Partial<Announcement> = {}): Announcement {
    return {
        id: "announcement-1",
        author: { id: "staff-1", username: "victorica", display_name: "Victorica" },
        title: "Doors open",
        body: "The library opens at **nine**.",
        excerpt: "The library opens at nine .",
        pinned: false,
        comment_count: 0,
        created_at: "2026-11-10T09:00:00Z",
        updated_at: "2026-11-10T09:00:00Z",
        ...overrides,
    };
}
