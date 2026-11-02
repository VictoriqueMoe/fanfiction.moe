import { describe, expect, it } from "vitest";
import { errorCode, errorMessage, errorStatus } from "./errorMessage";

describe("errorMessage", () => {
    it.each([
        ["an error with a message", new Error("that code is not right"), "that code is not right"],
        ["a plain string", "network down", "network down"],
        ["an error with only spaces", new Error("   "), "fallback"],
        ["something that is not an error", 42, "fallback"],
        ["nothing", null, "fallback"],
    ])("answers %s", (_name, thrown, want) => {
        // when
        const message = errorMessage(thrown, "fallback");

        // then
        expect(message).toBe(want);
    });
});

describe("errorCode", () => {
    it("reads the code the server sent", () => {
        // when
        const code = errorCode({ code: "two_factor_expired" });

        // then
        expect(code).toBe("two_factor_expired");
    });

    it.each([
        ["no code", {}],
        ["an empty code", { code: "" }],
        ["a code that is not text", { code: 4 }],
    ])("answers null for %s", (_name, thrown) => {
        // when
        const code = errorCode(thrown);

        // then
        expect(code).toBeNull();
    });
});

describe("errorStatus", () => {
    it("reads the HTTP status", () => {
        // when
        const status = errorStatus({ status: 429 });

        // then
        expect(status).toBe(429);
    });

    it("answers null without one", () => {
        // when
        const status = errorStatus(new Error("offline"));

        // then
        expect(status).toBeNull();
    });
});
