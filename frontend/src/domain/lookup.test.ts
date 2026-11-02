import { describe, expect, it } from "vitest";
import { firstLetter } from "./lookup";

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
