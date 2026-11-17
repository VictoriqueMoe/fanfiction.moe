import { act, renderHook, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";
import { providerWrapper } from "../test-utils/render";
import { useStoryEditor } from "./useStoryEditor";

type Checked = { onSuccess: (kept: { urls: string[] }) => void };

const checks = vi.hoisted(() => ({ asked: [] as string[][], answer: [] as string[] }));
const created = vi.hoisted(() => ({ mutateAsync: vi.fn(), isPending: false, error: null }));
const covers = vi.hoisted(() => ({ mutateAsync: vi.fn(), isPending: false, error: null }));

vi.mock("./mutations/works", async importOriginal => ({
    ...(await importOriginal<typeof import("./mutations/works")>()),
    useCreateWork: () => created,
    useUploadCover: () => covers,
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

const COVER = new File(["png"], "lamps.png", { type: "image/png" });

beforeEach(() => {
    checks.asked = [];
    checks.answer = [];
    created.mutateAsync.mockReset().mockResolvedValue({ id: "story-1" });
    covers.mutateAsync.mockReset().mockResolvedValue({ image_url: "/uploads/covers/lamps.webp" });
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

    it("posts the story, then gives it the chosen cover", async () => {
        // given
        const { result } = renderHook(() => useStoryEditor(null, { kind: "none", title: "Lamps" }), {
            wrapper: providerWrapper(),
        });
        act(() => {
            result.current.setCover({ kind: "replace", file: COVER });
        });

        // when
        const saved = await act(() => result.current.submit("in_progress"));

        // then
        expect(covers.mutateAsync).toHaveBeenCalledWith({ workId: "story-1", file: COVER });
        expect(saved).toEqual({ id: "story-1", coverError: null });
        expect(result.current.cover).toEqual({ kind: "keep" });
    });

    it("keeps the posted story when its cover is refused, and says why", async () => {
        // given
        const refused = new Error("file must be PNG, JPG, GIF, or WebP");
        covers.mutateAsync.mockRejectedValue(refused);
        const { result } = renderHook(() => useStoryEditor(null, { kind: "none", title: "Lamps" }), {
            wrapper: providerWrapper(),
        });
        act(() => {
            result.current.setCover({ kind: "replace", file: COVER });
        });

        // when
        const saved = await act(() => result.current.submit("in_progress"));

        // then
        expect(created.mutateAsync).toHaveBeenCalledOnce();
        expect(saved).toEqual({ id: "story-1", coverError: refused });
    });

    it("uploads nothing when no cover was chosen", async () => {
        // given
        const { result } = renderHook(() => useStoryEditor(null, { kind: "none", title: "Lamps" }), {
            wrapper: providerWrapper(),
        });

        // when
        const saved = await act(() => result.current.submit("draft"));

        // then
        expect(covers.mutateAsync).not.toHaveBeenCalled();
        expect(saved).toEqual({ id: "story-1", coverError: null });
    });
});
