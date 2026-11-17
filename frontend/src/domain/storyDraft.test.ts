import { describe, expect, it } from "vitest";
import { EMPTY_STORY_FORM, isResumable, parseStoryDraft } from "./storyDraft";

describe("parseStoryDraft", () => {
    it("reads a saved draft and fills fields added since it was saved", () => {
        // given
        const saved = JSON.stringify({ title: "Margins", body: "<p>Once</p>" });

        // when
        const got = parseStoryDraft(saved);

        // then
        expect(got).toEqual({ ...EMPTY_STORY_FORM, title: "Margins", body: "<p>Once</p>" });
    });

    it("turns the comma-separated tags of a draft saved before tags were pills into a list", () => {
        // given
        const saved = JSON.stringify({ title: "Margins", body: "<p>Once</p>", tags: "Slow burn, Letters,  slow burn" });

        // when
        const got = parseStoryDraft(saved);

        // then
        expect(got?.tags).toEqual(["Slow burn", "Letters"]);
    });

    it.each([
        { name: "nothing saved", raw: null },
        { name: "broken JSON", raw: "{title" },
        { name: "not an object", raw: "[1, 2]" },
        { name: "no body", raw: JSON.stringify({ title: "Margins" }) },
    ])("ignores $name", ({ raw }) => {
        // when
        const got = parseStoryDraft(raw);

        // then
        expect(got).toBeNull();
    });
});

describe("isResumable", () => {
    it.each([
        { name: "a draft with a title", draft: { ...EMPTY_STORY_FORM, title: "Margins" }, want: true },
        { name: "a draft with only spaces for a title", draft: { ...EMPTY_STORY_FORM, title: "  " }, want: false },
        { name: "no draft", draft: null, want: false },
    ])("offers $name: $want", ({ draft, want }) => {
        // when
        const got = isResumable(draft);

        // then
        expect(got).toBe(want);
    });
});
