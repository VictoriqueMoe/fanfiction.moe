import { describe, expect, it } from "vitest";
import { uploadPercent } from "./uploadProgress";

describe("uploadPercent", () => {
    it("rounds down so 100% only shows once every byte is sent", () => {
        // when
        const got = uploadPercent(999, 1000);

        // then
        expect(got).toBe(99);
    });

    it("says nothing is sent when the browser does not know the size", () => {
        // when
        const got = uploadPercent(500, 0);

        // then
        expect(got).toBe(0);
    });
});
