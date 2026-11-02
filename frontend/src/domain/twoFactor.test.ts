import { describe, expect, it } from "vitest";
import { isTwoFactorChallenge, recoveryCodesText } from "./twoFactor";

describe("isTwoFactorChallenge", () => {
    it("recognises the answer that asks for a second factor", () => {
        // when
        const challenged = isTwoFactorChallenge({ two_factor_required: true });

        // then
        expect(challenged).toBe(true);
    });

    it("treats a signed-in member as no challenge", () => {
        // when
        const challenged = isTwoFactorChallenge({ id: "1", username: "victorique", display_name: "Victorique" });

        // then
        expect(challenged).toBe(false);
    });
});

describe("recoveryCodesText", () => {
    it("names the site, explains the codes and lists one per line", () => {
        // when
        const text = recoveryCodesText("fanfiction.moe", ["abcde-fgh23", "jkmnp-qrs45"]);

        // then
        expect(text).toBe("fanfiction.moe recovery codes\nEach code works once.\n\nabcde-fgh23\njkmnp-qrs45");
    });
});
