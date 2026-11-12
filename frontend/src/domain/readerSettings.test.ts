import { describe, expect, it } from "vitest";
import { DEFAULT_READER_SETTINGS, parseReaderSettings, withAccountReaderSettings } from "./readerSettings";

describe("parseReaderSettings", () => {
    it("starts from the defaults when nothing is stored", () => {
        // when
        const got = parseReaderSettings(null);

        // then
        expect(got).toEqual(DEFAULT_READER_SETTINGS);
    });

    it("reads a stored choice", () => {
        // given
        const stored = JSON.stringify({
            typeface: "hand",
            size: "large",
            measure: "full",
            leading: "airy",
            layout: "scroll",
        });

        // when
        const got = parseReaderSettings(stored);

        // then
        expect(got).toEqual({ typeface: "hand", size: "large", measure: "full", leading: "airy", layout: "scroll" });
    });

    it("keeps the valid parts of a damaged entry and defaults the rest", () => {
        // given
        const stored = JSON.stringify({ typeface: "comic", size: "huge" });

        // when
        const got = parseReaderSettings(stored);

        // then
        expect(got).toEqual({ ...DEFAULT_READER_SETTINGS, size: "huge" });
    });

    it("takes the reading choices saved on the account over this device's, field by field", () => {
        // given
        const device = { ...DEFAULT_READER_SETTINGS, size: "large" as const, layout: "scroll" as const };

        // when
        const got = withAccountReaderSettings(device, { reader_typeface: "hand", reader_size: "enormous" });

        // then
        expect(got).toEqual({ ...device, typeface: "hand" });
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
