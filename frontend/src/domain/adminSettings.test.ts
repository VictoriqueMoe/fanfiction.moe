import { describe, expect, it } from "vitest";
import { changedSettings, SECRET_MASK, SETTING_SECTIONS } from "./adminSettings";

describe("changedSettings", () => {
    it("sends only what the admin changed, so an untouched secret stays masked", () => {
        // given
        const saved = { site_name: "fanfiction.moe", smtp_password: SECRET_MASK, maintenance_mode: "false" };
        const draft = { site_name: "fanfiction.moe", smtp_password: SECRET_MASK, maintenance_mode: "true" };

        // when
        const changed = changedSettings(saved, draft);

        // then
        expect(changed).toEqual({ maintenance_mode: "true" });
    });

    it("sends a cleared value, so a secret can be removed", () => {
        // when
        const changed = changedSettings({ smtp_password: SECRET_MASK }, { smtp_password: "" });

        // then
        expect(changed).toEqual({ smtp_password: "" });
    });
});

describe("SETTING_SECTIONS", () => {
    it("lists every setting once", () => {
        // when
        const keys = SETTING_SECTIONS.flatMap(section => section.fields.map(field => field.key));

        // then
        expect(new Set(keys).size).toBe(keys.length);
    });
});
