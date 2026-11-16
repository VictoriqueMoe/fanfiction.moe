import { renderHook } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { DEFAULT_READER_SETTINGS } from "../../domain/readerSettings";
import { makeWorkSummary } from "../../test-utils/fixtures/works";
import { providerWrapper } from "../../test-utils/render";
import type { Chapter, WorkDetail } from "../../types/api";
import { type StoryReaderOptions, useStoryReader } from "./useStoryReader";

const reading = vi.hoisted(() => ({
    record: vi.fn(),
    mark: { mutate: vi.fn(), isPending: false },
    loaded: [] as number[],
}));

vi.mock("../../hooks/mutations/works", () => ({
    useRecordReading: () => ({ mutate: reading.record }),
    useMarkRead: () => reading.mark,
}));
vi.mock("../../hooks/queries/works", () => ({
    useChapter: (_: string, chapterNumber: number) => ({
        chapter: reading.loaded.includes(chapterNumber) ? ({ chapter_number: chapterNumber } as Chapter) : null,
    }),
}));

const work: WorkDetail = {
    ...makeWorkSummary({ id: "w-1", chapter_count: 3 }),
    notes: "",
    allow_download: false,
    allow_kudos: true,
    chapters: [
        { id: "c-1", chapter_number: 1, title: "Rain", word_count: 900, comment_count: 0, waiting_pictures: 0 },
        { id: "c-2", chapter_number: 2, title: "Lanterns", word_count: 1200, comment_count: 0, waiting_pictures: 0 },
        { id: "c-3", chapter_number: 3, title: "Dawn", word_count: 800, comment_count: 0, waiting_pictures: 0 },
    ],
    reading_progress: 2,
    read_through: 1,
    viewer_blocked: false,
    viewer_kudos: false,
    viewer_subscribed: false,
    series: [],
    inspired_by: [],
    inspired: [],
    can_edit: false,
    can_add_chapter: false,
};

function openReader(options: Partial<StoryReaderOptions>) {
    return renderHook(
        () =>
            useStoryReader({
                work,
                current: 3,
                entire: false,
                settings: DEFAULT_READER_SETTINGS,
                signedIn: true,
                ...options,
            }),
        { wrapper: providerWrapper() },
    );
}

beforeEach(() => {
    reading.record.mockClear();
    reading.mark.mutate.mockClear();
    reading.loaded = [];
});

describe("useStoryReader", () => {
    it("saves the chapter the reader opens and not the ones fetched beside it", () => {
        // when
        openReader({ current: 2 });

        // then
        expect(new Set(reading.record.mock.calls.map(([change]) => JSON.stringify(change)))).toEqual(
            new Set([JSON.stringify({ workId: "w-1", chapterNumber: 2 })]),
        );
    });

    it.each([
        { name: "someone signed out", options: { signedIn: false } },
        { name: "someone reading it all on one page", options: { entire: true } },
    ])("saves no place for $name", ({ options }) => {
        // when
        openReader(options);

        // then
        expect(reading.record).not.toHaveBeenCalled();
    });

    it("marks the last chapter read when the reader reaches its end", () => {
        // given
        reading.loaded = [3];
        const { result } = openReader({ current: 3 });

        // when
        result.current.onReachEnd?.();

        // then
        expect(reading.mark.mutate).toHaveBeenCalledWith({ workId: "w-1", chapterNumber: 3 });
    });

    it.each([
        { name: "before the chapter has loaded", loaded: [], current: 3 },
        { name: "for a chapter already read", loaded: [1], current: 1 },
    ])("does not watch for the end $name", ({ loaded, current }) => {
        // given
        reading.loaded = loaded;

        // when
        const { result } = openReader({ current });

        // then
        expect(result.current.onReachEnd).toBeUndefined();
    });
});
