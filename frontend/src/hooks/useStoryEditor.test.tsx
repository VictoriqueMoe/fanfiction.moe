import { act, renderHook, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";
import { providerWrapper } from "../test-utils/render";
import { useStoryEditor } from "./useStoryEditor";

type Checked = { onSuccess: (kept: { urls: string[] }) => void };

const checks = vi.hoisted(() => ({ asked: [] as string[][], answer: [] as string[] }));

vi.mock("./mutations/works", async importOriginal => ({
    ...(await importOriginal<typeof import("./mutations/works")>()),
    useKeptStoryImages: () => ({
        error: null,
        mutate: (urls: string[], { onSuccess }: Checked) => {
            checks.asked.push(urls);
            onSuccess({ urls: checks.answer });
        },
    }),
}));

const KEPT = "/uploads/story-images/kept_1.webp";
const GONE = "/uploads/story-images/gone_1.webp";

beforeEach(() => {
    checks.asked = [];
    checks.answer = [];
    LocalStorage.remove(STORAGE_KEYS.STORY_DRAFT);
});

describe("useStoryEditor", () => {
    it("tells the writer which images of a resumed story were removed, and lists them to upload again", async () => {
        // given a story kept on this device whose second image was deleted while it sat unsaved
        LocalStorage.setJSON(STORAGE_KEYS.STORY_DRAFT, {
            title: "Lamps",
            body: `<p>a</p><img src="${KEPT}" alt="Kept"><img src="${GONE}" alt="Gone">`,
        });
        checks.answer = [KEPT];
        const { result } = renderHook(() => useStoryEditor(null, {}), { wrapper: providerWrapper() });

        // when
        act(() => {
            result.current.resume();
        });

        // then
        await waitFor(() => {
            expect(result.current.removedPictures).toBe(1);
        });
        expect(checks.asked).toEqual([[KEPT, GONE]]);
        expect(result.current.form.body).toBe(
            `<p>a</p><img src="${KEPT}" alt="Kept"><img data-picture-waiting="" alt="Gone">`,
        );
    });

    it("asks nothing for a resumed story without images", () => {
        // given
        LocalStorage.setJSON(STORAGE_KEYS.STORY_DRAFT, { title: "Words", body: "<p>Only words.</p>" });
        const { result } = renderHook(() => useStoryEditor(null, {}), { wrapper: providerWrapper() });

        // when
        act(() => {
            result.current.resume();
        });

        // then
        expect(checks.asked).toEqual([]);
        expect(result.current.removedPictures).toBe(0);
        expect(result.current.form.body).toBe("<p>Only words.</p>");
    });
});
