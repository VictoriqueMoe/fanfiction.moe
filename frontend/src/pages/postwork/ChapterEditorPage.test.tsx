import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeWorkSummary } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import type { Chapter, WorkSummary } from "../../types/api";
import { ChapterEditorPage } from "./ChapterEditorPage";

const mutations = vi.hoisted(() => ({
    create: { mutate: vi.fn(), isPending: false, error: null },
    save: { mutate: vi.fn(), isPending: false, error: null },
    remove: { mutate: vi.fn(), isPending: false, error: null },
}));

const CHAPTER: Chapter = {
    id: "chapter-2",
    chapter_number: 2,
    title: "The Key",
    word_count: 3,
    comment_count: 0,
    body: "<p>She turned it.</p>",
    notes_before: "",
    notes_after: "",
    has_prev: true,
    has_next: false,
    created_at: "2026-11-10T10:00:00Z",
    updated_at: "2026-11-10T10:00:00Z",
};

const story = vi.hoisted(() => ({ overrides: {} as Partial<WorkSummary> }));

vi.mock("../../hooks/queries/works", () => ({
    useWork: () => ({ work: makeWorkSummary({ id: "work-1", chapter_count: 2, ...story.overrides }), loading: false }),
    useChapter: (_: string, chapterNumber: number) => ({
        chapter: chapterNumber === 2 ? CHAPTER : null,
        loading: false,
    }),
}));
vi.mock("../../hooks/mutations/works", () => ({
    useCreateChapter: () => mutations.create,
    useUpdateChapter: () => mutations.save,
    useDeleteChapter: () => mutations.remove,
}));
vi.mock("../../components/StoryTextEditor/StoryTextEditor", () => ({ StoryTextEditor: () => null }));

beforeEach(() => {
    mutations.save.mutate.mockReset();
    story.overrides = {};
});

describe("ChapterEditorPage", () => {
    it("saves an edit without showing it as an update unless the writer ticks the box", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<ChapterEditorPage />, {
            route: "/stories/work-1/chapters/2/edit",
            path: "/stories/:workId/chapters/:chapterNumber/edit",
        });

        // when
        await user.click(screen.getByRole("button", { name: "Save chapter" }));

        // then
        expect(screen.getByRole("checkbox", { name: /Show this as an update/ })).not.toBeChecked();
        expect(mutations.save.mutate).toHaveBeenCalledWith(
            { chapterId: "chapter-2", input: expect.objectContaining({ show_as_update: false }) },
            expect.anything(),
        );
    });

    it("shows the edit as an update when the writer ticks the box", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<ChapterEditorPage />, {
            route: "/stories/work-1/chapters/2/edit",
            path: "/stories/:workId/chapters/:chapterNumber/edit",
        });

        // when
        await user.click(screen.getByRole("checkbox", { name: /Show this as an update/ }));
        await user.click(screen.getByRole("button", { name: "Save chapter" }));

        // then
        expect(mutations.save.mutate).toHaveBeenCalledWith(
            { chapterId: "chapter-2", input: expect.objectContaining({ show_as_update: true }) },
            expect.anything(),
        );
    });

    it("offers no box on a new chapter, which always returns the story to the shelves", () => {
        // when
        renderWithProviders(<ChapterEditorPage />, {
            route: "/stories/work-1/chapters/new",
            path: "/stories/:workId/chapters/new",
        });

        // then
        expect(screen.getByRole("button", { name: "Post chapter" })).toBeInTheDocument();
        expect(screen.queryByRole("checkbox", { name: /Show this as an update/ })).not.toBeInTheDocument();
    });

    it.each([
        { kind: "a draft", overrides: { status: "draft" } },
        { kind: "a link-only story", overrides: { visibility: "unlisted" } },
    ] satisfies { kind: string; overrides: Partial<WorkSummary> }[])(
        "offers no box when editing $kind, which is never on the shelves",
        ({ overrides }) => {
            // given
            story.overrides = overrides;

            // when
            renderWithProviders(<ChapterEditorPage />, {
                route: "/stories/work-1/chapters/2/edit",
                path: "/stories/:workId/chapters/:chapterNumber/edit",
            });

            // then
            expect(screen.getByRole("button", { name: "Save chapter" })).toBeInTheDocument();
            expect(screen.queryByRole("checkbox", { name: /Show this as an update/ })).not.toBeInTheDocument();
        },
    );
});
