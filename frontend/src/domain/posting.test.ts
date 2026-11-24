import { describe, expect, it, vi } from "vitest";
import type { SearchResult } from "../types/api";
import {
    applyCover,
    carryCharacters,
    coverErrorFrom,
    listedTitleOf,
    newCharacter,
    newFandom,
    pairingProblems,
    parseTags,
    type PickedCharacter,
    type PickedPairing,
    toCharacterChoices,
    toNewFandoms,
    toPairingChoices,
    withoutCharacter,
    withTags,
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

function picked(id: string): PickedCharacter {
    return { id, name: id, isOriginal: false, fanMade: false, categoryId: "c-gosick", isNew: false };
}

function pairing(...members: string[]): PickedPairing {
    return { kind: "romantic", side: false, members, editing: false };
}

describe("pairingProblems", () => {
    it("is quiet when every pairing has two characters", () => {
        // when
        const got = pairingProblems([pairing("a", "b"), pairing("a", "c")]);

        // then
        expect(got).toEqual([]);
    });

    it("points out a pairing with only one character", () => {
        // when
        const got = pairingProblems([pairing("a", "b"), pairing("c")]);

        // then
        expect(got).toEqual(["Relationship 2 needs a second character."]);
    });

    it("points out the same characters paired the same way twice, but not as another type", () => {
        // when
        const got = pairingProblems([
            pairing("a", "b"),
            { ...pairing("b", "a"), kind: "platonic" },
            { ...pairing("b", "a"), side: true },
        ]);

        // then
        expect(got).toEqual(["Relationship 3 is the same as relationship 1."]);
    });

    it("asks for Done on a pairing still being edited", () => {
        // when
        const got = pairingProblems([{ ...pairing("a", "b"), editing: true }]);

        // then
        expect(got).toEqual(["Click Done on relationship 1 to keep it."]);
    });
});

describe("withoutCharacter", () => {
    it("takes a removed character out of every pairing they were in", () => {
        // when
        const got = withoutCharacter([pairing("a", "b"), { ...pairing("a", "c"), kind: "platonic" }], "a");

        // then
        expect(got).toEqual([pairing("b"), { ...pairing("c"), kind: "platonic" }]);
    });
});

describe("toPairingChoices", () => {
    it("sends each pairing's characters by their place in the cast", () => {
        // when
        const got = toPairingChoices(
            [pairing("c", "a"), { kind: "platonic", side: true, members: ["a", "gone", "b"], editing: false }],
            [picked("a"), picked("b"), picked("c")],
        );

        // then
        expect(got).toEqual([
            { kind: "romantic", side: false, members: [2, 0] },
            { kind: "platonic", side: true, members: [0, 1] },
        ]);
    });
});

describe("toCharacterChoices", () => {
    it("sends a typed character with the fandom it belongs to, or with none for the writer's own OC", () => {
        // given
        const kazuya = newCharacter("Kazuya", "c-gosick", false);
        const avril = newCharacter("Avril", "", true);

        // when
        const got = toCharacterChoices([picked("victorique"), kazuya, avril], []);

        // then
        expect(got).toEqual([
            { id: "victorique" },
            { new: { name: "Kazuya", is_original: false, category_id: "c-gosick", new_fandom: null } },
            { new: { name: "Avril", is_original: true, category_id: null, new_fandom: null } },
        ]);
    });

    it("points a character of a fandom typed in the form at that fandom's place in the list", () => {
        // given
        const lanterns = newFandom("Lantern Isles", "books", false);
        const keeper = newCharacter("Keeper", lanterns.id, false);

        // when
        const got = toCharacterChoices([keeper], [newFandom("Other Work", "films", false), lanterns]);

        // then
        expect(got).toEqual([{ new: { name: "Keeper", is_original: false, category_id: null, new_fandom: 1 } }]);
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

describe("withTags", () => {
    it("adds each new tag typed or pasted, skipping ones the story already has", () => {
        // when
        const got = withTags(["Slow burn"], "slow burn, Found family,Letters");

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
        fanMade: false,
        categoryId: "avengers",
        isNew: false,
    };
    const hank: PickedCharacter = {
        id: "hank",
        name: "Hank McCoy",
        isOriginal: false,
        fanMade: false,
        categoryId: "xmen",
        isNew: false,
    };
    const mine: PickedCharacter = {
        id: "mine",
        name: "Ser Ambrose",
        isOriginal: true,
        fanMade: false,
        categoryId: "",
        isNew: false,
    };

    it("carries a character from a removed fandom into the new one, keeping their pairings", () => {
        // given
        const moved = newCharacter("Erik Lehnsherr", "xmen", false);

        // when
        const got = carryCharacters([erik, hank, mine], [pairing("erik", "hank")], [xmen]);

        // then nothing is dropped, and only the stranded character moves
        expect(got.characters).toEqual([moved, hank, mine]);
        expect(got.pairings).toEqual([pairing(moved.id, "hank")]);
        expect(got.carried).toEqual(["Erik Lehnsherr"]);
    });

    it("leaves every character alone while no fandom is picked", () => {
        // when
        const got = carryCharacters([erik], [], []);

        // then
        expect(got.characters).toEqual([erik]);
        expect(got.carried).toEqual([]);
    });
});

describe("applyCover", () => {
    it("uploads a newly chosen picture, takes off a removed cover, and leaves a kept one alone", async () => {
        // given
        const file = new File(["png"], "lamps.png", { type: "image/png" });
        const upload = vi.fn(() => Promise.resolve());
        const remove = vi.fn(() => Promise.resolve());

        // when
        await applyCover({ kind: "replace", file }, upload, remove);
        await applyCover({ kind: "remove" }, upload, remove);
        await applyCover({ kind: "keep" }, upload, remove);

        // then
        expect(upload).toHaveBeenCalledTimes(1);
        expect(upload).toHaveBeenCalledWith(file);
        expect(remove).toHaveBeenCalledTimes(1);
    });

    it("hands back the upload's failure", async () => {
        // given
        const failure = new Error("too big");

        // when
        const got = applyCover(
            { kind: "replace", file: new File(["png"], "lamps.png") },
            () => Promise.reject(failure),
            () => Promise.resolve(),
        );

        // then
        await expect(got).rejects.toBe(failure);
    });
});

describe("coverErrorFrom", () => {
    it("reads a cover failure passed along with the page change, and nothing else", () => {
        // when
        const got = [
            coverErrorFrom({ coverError: "too big" }),
            coverErrorFrom(null),
            coverErrorFrom({ coverError: 3 }),
        ];

        // then
        expect(got).toEqual(["too big", null, null]);
    });
});
