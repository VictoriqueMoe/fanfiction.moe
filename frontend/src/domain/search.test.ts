import { describe, expect, it } from "vitest";
import type { SearchResult } from "../types/api";
import { searchResultHint } from "./search";

function result(edit: Partial<SearchResult>): SearchResult {
    return {
        type: "fandom",
        id: "id",
        parent_id: null,
        parent_title: null,
        title: "GOSICK",
        url: "/categories/id",
        author: { username: "marginalia", display_name: "" },
        created_at: "2026-11-02T00:00:00Z",
        exact: false,
        ...edit,
    };
}

describe("searchResultHint", () => {
    it.each([
        { name: "a story names its author", edit: { type: "fanfic" as const }, want: "Story by marginalia" },
        {
            name: "a universe prefers the display name",
            edit: { type: "universe" as const, author: { username: "m", display_name: "Marginalia" } },
            want: "Universe by Marginalia",
        },
        {
            name: "a character names its fandom",
            edit: { type: "character" as const, parent_title: "GOSICK" },
            want: "Character in GOSICK",
        },
        {
            name: "an announcement says what it is",
            edit: { type: "announcement" as const, title: "Doors open" },
            want: "Announcement",
        },
        {
            name: "a fandom names its media type",
            edit: { parent_title: "Anime & Manga" },
            want: "Fandom, Anime & Manga",
        },
    ])("$name", ({ edit, want }) => {
        // when
        const got = searchResultHint(result(edit));

        // then
        expect(got).toBe(want);
    });
});
