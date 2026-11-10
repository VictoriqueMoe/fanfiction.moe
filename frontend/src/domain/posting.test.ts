import { describe, expect, it } from "vitest";
import type { SearchResult } from "../types/api";
import {
    carryCharacters,
    listedTitleOf,
    newCharacter,
    newFandom,
    pairingProblems,
    parseTags,
    type PickedCharacter,
    toCharacterChoices,
    toNewFandoms,
    toWorkCharacters,
} from "./posting";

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
        expect(got).toEqual([{ id: "a", name: "a", is_original: false, category_id: "c-gosick", pairing_group: 1 }]);
    });
});

describe("toCharacterChoices", () => {
    it("sends a typed character with the fandom it belongs to, or with none for the writer's own OC", () => {
        // given
        const kazuya = { ...newCharacter("Kazuya", "c-gosick", false), pairing: 1 };
        const avril = { ...newCharacter("Avril", "", true), pairing: 1 };

        // when
        const got = toCharacterChoices([picked("victorique", null), kazuya, avril], []);

        // then
        expect(got).toEqual([
            { id: "victorique", pairing_group: null },
            {
                pairing_group: 0,
                new: { name: "Kazuya", is_original: false, category_id: "c-gosick", new_fandom: null },
            },
            { pairing_group: 0, new: { name: "Avril", is_original: true, category_id: null, new_fandom: null } },
        ]);
    });

    it("points a character of a fandom typed in the form at that fandom's place in the list", () => {
        // given
        const lanterns = newFandom("Lantern Isles", "books", false);
        const keeper = newCharacter("Keeper", lanterns.id, false);

        // when
        const got = toCharacterChoices([keeper], [newFandom("Other Work", "films", false), lanterns]);

        // then
        expect(got).toEqual([
            { pairing_group: null, new: { name: "Keeper", is_original: false, category_id: null, new_fandom: 1 } },
        ]);
    });
});

describe("toNewFandoms", () => {
    it("sends each typed fandom's name, media type and whether it is a different work", () => {
        // when
        const got = toNewFandoms([newFandom("Monster", "films", true)]);

        // then
        expect(got).toEqual([{ name: "Monster", media_type: "films", different_work: true }]);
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

describe("carryCharacters", () => {
    const xmen = { id: "xmen", name: "X-Men", kind: "media", mediaType: "comics", owner: null, isNew: false } as const;
    const erik: PickedCharacter = {
        id: "erik",
        name: "Erik Lehnsherr",
        isOriginal: false,
        categoryId: "avengers",
        pairing: 1,
        isNew: false,
    };
    const hank: PickedCharacter = {
        id: "hank",
        name: "Hank McCoy",
        isOriginal: false,
        categoryId: "xmen",
        pairing: null,
        isNew: false,
    };
    const mine: PickedCharacter = {
        id: "mine",
        name: "Ser Ambrose",
        isOriginal: true,
        categoryId: "",
        pairing: null,
        isNew: false,
    };

    it("carries a character from a removed fandom into the new one, keeping their pairing", () => {
        // when
        const got = carryCharacters([erik, hank, mine], [xmen]);

        // then nothing is dropped, and only the stranded character moves
        expect(got.characters).toEqual([{ ...newCharacter("Erik Lehnsherr", "xmen", false), pairing: 1 }, hank, mine]);
        expect(got.carried).toEqual(["Erik Lehnsherr"]);
    });

    it("leaves every character alone while no fandom is picked", () => {
        // when
        const got = carryCharacters([erik], []);

        // then
        expect(got.characters).toEqual([erik]);
        expect(got.carried).toEqual([]);
    });
});
