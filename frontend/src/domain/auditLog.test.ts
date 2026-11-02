import { describe, expect, it } from "vitest";
import { auditActionLabel } from "./auditLog";
import { roleLabel } from "./roles";

describe("auditActionLabel", () => {
    it("names a known action in plain words", () => {
        // when
        const label = auditActionLabel("ban_user");

        // then
        expect(label).toBe("Banned");
    });

    it("still reads an action it does not know yet", () => {
        // when
        const label = auditActionLabel("fanfic_delete_admin");

        // then
        expect(label).toBe("fanfic delete admin");
    });
});

describe("roleLabel", () => {
    it.each([
        [undefined, "Member"],
        ["", "Member"],
        ["wrangler", "Wrangler"],
        ["super_admin", "Super admin"],
    ])("labels %s as %s", (role, want) => {
        // when
        const label = roleLabel(role);

        // then
        expect(label).toBe(want);
    });
});
