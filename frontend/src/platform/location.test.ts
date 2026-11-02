import { afterEach, describe, expect, it } from "vitest";
import { clearLocationToken, readLocationToken } from "./location";

afterEach(() => {
    window.history.replaceState(null, "", "/");
});

describe("readLocationToken", () => {
    it("reads the token the email put in the fragment", () => {
        // given
        window.history.replaceState(null, "", "/reset-password#token=abc123");

        // when
        const token = readLocationToken();

        // then
        expect(token).toBe("abc123");
    });

    it.each([
        ["no fragment", "/reset-password"],
        ["a fragment without a token", "/reset-password#section"],
    ])("answers nothing for %s", (_name, url) => {
        // given
        window.history.replaceState(null, "", url);

        // when
        const token = readLocationToken();

        // then
        expect(token).toBe("");
    });
});

describe("clearLocationToken", () => {
    it("removes the fragment so the token leaves the address bar and history", () => {
        // given
        window.history.replaceState(null, "", "/verify-email?from=mail#token=abc123");

        // when
        clearLocationToken();

        // then
        expect(window.location.pathname).toBe("/verify-email");
        expect(window.location.search).toBe("?from=mail");
        expect(window.location.hash).toBe("");
    });
});
