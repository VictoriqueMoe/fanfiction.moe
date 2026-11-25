import { describe, expect, it } from "vitest";
import type { SearchResult } from "../types/api";
import { groupedByType, searchResultHint } from "./search";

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
            name: "an anonymous story names no one",
            edit: { type: "fanfic" as const, author: { username: "", display_name: "" } },
            want: "Story by Anonymous",
        },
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
            name: "a member shows their username",
            edit: {
                type: "user" as const,
                title: "Lantern Glass",
                author: { username: "lanternglass", display_name: "Lantern Glass" },
            },
            want: "Member, @lanternglass",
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

describe("groupedByType", () => {
    it("gathers results by kind in the given order and keeps the best match first within each", () => {
        // given
        const results = [
            result({ id: "javadi", type: "character" }),
            result({ id: "victoria", type: "user" }),
            result({ id: "neptunia", type: "fandom" }),
            result({ id: "queen", type: "character" }),
        ];

        // when
        const got = groupedByType(results, ["fanfic", "fandom", "character", "user"]);

        // then
        expect(got.map(found => found.id)).toEqual(["neptunia", "javadi", "queen", "victoria"]);
    });
});
