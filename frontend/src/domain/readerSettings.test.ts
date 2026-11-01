import { describe, expect, it } from "vitest";
import { DEFAULT_READER_SETTINGS, parseReaderSettings } from "./readerSettings";

describe("parseReaderSettings", () => {
    it("starts from the defaults when nothing is stored", () => {
        // when
        const got = parseReaderSettings(null);

        // then
        expect(got).toEqual(DEFAULT_READER_SETTINGS);
    });

    it("reads a stored choice", () => {
        // given
        const stored = JSON.stringify({ typeface: "sans", size: "large", measure: "wide", leading: "airy" });

        // when
        const got = parseReaderSettings(stored);

        // then
        expect(got).toEqual({ typeface: "sans", size: "large", measure: "wide", leading: "airy" });
    });

    it("keeps the valid parts of a damaged entry and defaults the rest", () => {
        // given
        const stored = JSON.stringify({ typeface: "comic", size: "huge" });

        // when
        const got = parseReaderSettings(stored);

        // then
        expect(got).toEqual({ ...DEFAULT_READER_SETTINGS, size: "huge" });
    });

    it.each([{ stored: "not json" }, { stored: "42" }, { stored: "null" }])(
        "falls back to the defaults for $stored",
        ({ stored }) => {
            // when
            const got = parseReaderSettings(stored);

            // then
            expect(got).toEqual(DEFAULT_READER_SETTINGS);
        },
    );
});
