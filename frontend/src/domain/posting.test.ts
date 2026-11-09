import { describe, expect, it } from "vitest";
import type { SearchResult } from "../types/api";
import { listedTitleOf, pairingProblems, parseTags, type PickedCharacter, toWorkCharacters } from "./posting";

function result(type: SearchResult["type"], id: string): SearchResult {
    return {
        type,
        id,
        parent_id: null,
        parent_title: null,
        title: "Attack on Titan Season 3",
        url: "",
        author: { username: "", display_name: "" },
        created_at: "",
        exact: false,
    };
}

describe("listedTitleOf", () => {
    it("reads the list and the title's ID from an outside title", () => {
        // when
        const got = listedTitleOf(result("title", "anime:35760"));

        // then
        expect(got).toEqual({ kind: "anime", externalId: "35760" });
    });

    it.each([
        { name: "a fandom", type: "fandom" as const, id: "anime:1" },
        { name: "a title without a list", type: "title" as const, id: "35760" },
    ])("ignores $name", ({ type, id }) => {
        // when
        const got = listedTitleOf(result(type, id));

        // then
        expect(got).toBeNull();
    });
});

function picked(id: string, pairing: number | null): PickedCharacter {
    return { id, name: id, isOriginal: false, categoryId: "c-gosick", pairing, isNew: false };
}

describe("pairingProblems", () => {
    it("is quiet when every pairing has two characters", () => {
        // when
        const got = pairingProblems([picked("a", 1), picked("b", 1), picked("c", null)]);

        // then
        expect(got).toEqual([]);
    });

    it("points out a pairing with only one character", () => {
        // when
        const got = pairingProblems([picked("a", 1), picked("b", 1), picked("c", 2)]);

        // then
        expect(got).toEqual(["Pairing 2 needs a second character."]);
    });
});

describe("toWorkCharacters", () => {
    it("carries each pairing number over to what readers see", () => {
        // when
        const got = toWorkCharacters([picked("a", 1)]);

        // then
        expect(got).toEqual([{ id: "a", name: "a", is_original: false, pairing_group: 1 }]);
    });
});

describe("parseTags", () => {
    it("splits on commas, tidies spaces and drops repeats and blanks", () => {
        // when
        const got = parseTags(" Slow burn,slow  burn, , Found family ,Letters");

        // then
        expect(got).toEqual(["Slow burn", "Found family", "Letters"]);
    });
});
