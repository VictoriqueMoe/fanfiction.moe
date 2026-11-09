import { describe, expect, it } from "vitest";
import { changedSettings, isSettingShown, SECRET_MASK, SETTING_SECTIONS, type SettingField } from "./adminSettings";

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

describe("isSettingShown", () => {
    const field: SettingField = {
        key: "smtp_host",
        label: "SMTP host",
        kind: "text",
        shownWhen: { key: "email_provider", value: "smtp" },
    };

    it("shows a field when the setting it depends on has the value it needs", () => {
        // when
        const shown = isSettingShown(field, { email_provider: "smtp" });

        // then
        expect(shown).toBe(true);
    });

    it("hides a field when the setting it depends on has another value", () => {
        // when
        const shown = isSettingShown(field, { email_provider: "cloudflare" });

        // then
        expect(shown).toBe(false);
    });

    it("always shows a field that depends on nothing", () => {
        // when
        const shown = isSettingShown({ key: "site_name", label: "Site name", kind: "text" }, {});

        // then
        expect(shown).toBe(true);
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
