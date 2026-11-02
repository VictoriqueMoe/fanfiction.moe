import { describe, expect, it } from "vitest";
import { isSafeReturnPath, returnPathFrom, returnState } from "./returnTo";

describe("isSafeReturnPath", () => {
    it.each([
        ["a page on this site", "/stories/42", true],
        ["a page with a query", "/search?q=gosick", true],
        ["another site", "https://example.com/", false],
        ["a protocol-relative address", "//example.com/", false],
        ["a backslash trick", "/\\example.com", false],
        ["a control character", "/stories\n42", false],
        ["the API", "/api/v1/auth/session", false],
        ["the API root", "/API", false],
        ["a relative path", "stories/42", false],
    ])("treats %s as %s", (_name, path, want) => {
        // when
        const safe = isSafeReturnPath(path);

        // then
        expect(safe).toBe(want);
    });
});

describe("returnPathFrom", () => {
    it("reads back the path a guard stored", () => {
        // given
        const state = returnState("/stories/new", "?draft=1");

        // when
        const path = returnPathFrom(state);

        // then
        expect(path).toBe("/stories/new?draft=1");
    });

    it.each([
        ["no state", null],
        ["a state without a path", { other: "/" }],
        ["a path to another site", { from: "https://example.com/" }],
        ["a path that is not text", { from: 42 }],
    ])("ignores %s", (_name, state) => {
        // when
        const path = returnPathFrom(state);

        // then
        expect(path).toBeNull();
    });
});
