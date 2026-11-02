import { describe, expect, it } from "vitest";
import { pickerColour } from "./colour";

describe("pickerColour", () => {
    it.each([
        { name: "a full hex colour, lower-cased", colour: "#A3305A", want: "#a3305a" },
        { name: "a short hex colour, spelled out", colour: "#F0c", want: "#ff00cc" },
        { name: "an rgb colour, as the editor writes it", colour: "rgb(18, 171, 52)", want: "#12ab34" },
        { name: "an rgb part above 255", colour: "rgb(300, 0, 0)", want: null },
        { name: "no colour", colour: undefined, want: null },
        { name: "a named colour the picker cannot show", colour: "red", want: null },
    ])("reads $name", ({ colour, want }) => {
        // when
        const got = pickerColour(colour);

        // then
        expect(got).toBe(want);
    });
});
