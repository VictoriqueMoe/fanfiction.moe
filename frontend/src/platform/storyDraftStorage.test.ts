import { afterEach, describe, expect, it, vi } from "vitest";
import { EMPTY_STORY_FORM } from "../domain/storyDraft";
import { setPlatformErrorReporter } from "./errorReporter";
import { clearStoryDraft, readStoryDraft, STORY_DRAFT_STORAGE_KEY, writeStoryDraft } from "./storyDraftStorage";

afterEach(() => {
    vi.restoreAllMocks();
    localStorage.removeItem(STORY_DRAFT_STORAGE_KEY);
});

describe("story draft storage", () => {
    it("reads back what was written and forgets it once cleared", () => {
        // given
        const draft = { ...EMPTY_STORY_FORM, title: "Margins", body: "<p>Once</p>" };

        // when
        const saved = writeStoryDraft(draft);
        const read = readStoryDraft();
        clearStoryDraft();
        const cleared = readStoryDraft();

        // then
        expect(saved).toBe(true);
        expect(read).toEqual(draft);
        expect(cleared).toBeNull();
    });

    it("reports a full storage and says the draft was not saved", () => {
        // given
        const report = vi.fn();
        setPlatformErrorReporter(report);
        const failure = new DOMException("the quota is exhausted", "QuotaExceededError");
        vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
            throw failure;
        });

        // when
        const saved = writeStoryDraft(EMPTY_STORY_FORM);

        // then
        expect(saved).toBe(false);
        expect(report).toHaveBeenCalledWith(failure, { source: "storage" });
    });

    it("reports a storage read that throws and offers no draft", () => {
        // given
        const report = vi.fn();
        setPlatformErrorReporter(report);
        const failure = new DOMException("site data is disabled", "SecurityError");
        vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
            throw failure;
        });

        // when
        const read = readStoryDraft();

        // then
        expect(read).toBeNull();
        expect(report).toHaveBeenCalledWith(failure, { source: "storage" });
    });
});
