import { describe, expect, it } from "vitest";
import { exactMatch, firstLetter, matchByName, SIMILARITY_THRESHOLD, similarity } from "./lookup";

const FANDOMS = [
    { name: "GOSICK", aliases: ["Gosick", "ゴシック"] },
    { name: "Psycho-Pass", aliases: ["PSYCHO-PASS"] },
    { name: "Fullmetal Alchemist", aliases: ["FMA"] },
    { name: "Gosick Red", aliases: [] },
];

describe("matchByName", () => {
    it("ranks an exact name before names that only start with the query", () => {
        // when
        const got = matchByName("gosick", FANDOMS);

        // then
        expect(got.map(candidate => candidate.name)).toEqual(["GOSICK", "Gosick Red"]);
    });

    it("finds a fandom by another name", () => {
        // when
        const got = matchByName("ゴシック", FANDOMS);

        // then
        expect(got.map(candidate => candidate.name)).toEqual(["GOSICK"]);
    });

    it("ignores case and punctuation", () => {
        // when
        const got = matchByName("psycho pass", FANDOMS);

        // then
        expect(got.map(candidate => candidate.name)).toEqual(["Psycho-Pass"]);
    });

    it("finds a fandom by the start of a later word", () => {
        // when
        const got = matchByName("alch", FANDOMS);

        // then
        expect(got.map(candidate => candidate.name)).toEqual(["Fullmetal Alchemist"]);
    });

    it("does not suggest a fandom just because the letters sit inside a word", () => {
        // given
        const fandoms = [{ name: "Sherlock Holmes", aliases: ["Sherlock Holmes - Arthur Conan Doyle"] }];

        // when
        const got = matchByName("oc", fandoms);

        // then
        expect(got).toEqual([]);
    });

    it("finds nothing for an empty query", () => {
        // when
        const got = matchByName("  ", FANDOMS);

        // then
        expect(got).toEqual([]);
    });
});

describe("exactMatch", () => {
    it("treats an alias as an exact name", () => {
        // when
        const got = exactMatch("fma", FANDOMS);

        // then
        expect(got?.name).toBe("Fullmetal Alchemist");
    });

    it("finds nothing for a name that is only similar", () => {
        // when
        const got = exactMatch("Gosik", FANDOMS);

        // then
        expect(got).toBeUndefined();
    });
});

describe("similarity", () => {
    it("scores a one-letter typo above the pg_trgm default threshold", () => {
        // when
        const got = similarity("Gosik", "GOSICK");

        // then
        expect(got).toBeGreaterThanOrEqual(SIMILARITY_THRESHOLD);
    });

    it("scores unrelated names below the threshold", () => {
        // when
        const got = similarity("Mushishi", "GOSICK");

        // then
        expect(got).toBeLessThan(SIMILARITY_THRESHOLD);
    });
});

describe("matchByName with a typo", () => {
    it("still finds the fandom, after the closer matches", () => {
        // when
        const got = matchByName("Gosik", FANDOMS);

        // then
        expect(got.map(candidate => candidate.name)).toEqual(["GOSICK", "Gosick Red"]);
    });
});

describe("firstLetter", () => {
    it.each([
        { name: "Émile", want: "E" },
        { name: "mushishi", want: "M" },
        { name: "ゴシック", want: "#" },
        { name: "07-Ghost", want: "#" },
    ])("files $name under $want", ({ name, want }) => {
        // when
        const got = firstLetter(name);

        // then
        expect(got).toBe(want);
    });
});
