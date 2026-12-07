import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { makeWorkSummary } from "../../test-utils/fixtures/works";
import { renderWithProviders } from "../../test-utils/render";
import type { Series, WorkSummary } from "../../types/api";
import { SeriesPage } from "./SeriesPage";

const addStory = vi.hoisted(() => vi.fn());
const updateSeries = vi.hoisted(() => vi.fn());
const uploadCover = vi.hoisted(() => vi.fn());
const queries = vi.hoisted(() => ({ useSeries: vi.fn(), useSubscriptionState: vi.fn() }));
const works = vi.hoisted(() => ({ useAuthorWorks: vi.fn(), useLanguages: () => ({ languages: [] }) }));

vi.mock("../../hooks/queries/shelf", () => queries);
vi.mock("../../hooks/queries/works", () => works);
vi.mock("../../hooks/mutations/shelf", () => {
    const idle = () => ({ mutate: vi.fn(), isPending: false, error: null });

    return {
        useAddSeriesStory: () => ({ mutate: addStory, isPending: false, error: null }),
        useUpdateSeries: () => ({ mutate: updateSeries, isPending: false, error: null }),
        useDeleteSeries: idle,
        useRemoveSeriesStory: idle,
        useReorderSeries: idle,
        useSubscribe: idle,
        useUnsubscribe: idle,
        useUploadSeriesCover: () => ({ mutateAsync: uploadCover, isPending: false, error: null }),
        useRemoveSeriesCover: () => ({ mutateAsync: vi.fn(), isPending: false, error: null }),
    };
});

const owner = makeSessionUser();

function story(id: string, title: string): WorkSummary {
    return makeWorkSummary({ id, title });
}

function seriesWith(stories: WorkSummary[], authorId = owner.id): Series {
    return {
        id: "series-1",
        author: { id: authorId, username: owner.username, display_name: "Me" },
        title: "Lanterns",
        summary: "",
        is_complete: false,
        story_count: stories.length,
        hidden_count: 0,
        stories,
        created_at: "2026-11-01T10:00:00Z",
        updated_at: "2026-11-08T10:00:00Z",
    };
}

function authorHas(stories: WorkSummary[]) {
    works.useAuthorWorks.mockReturnValue({
        list: { fanfics: stories, total: stories.length, limit: 20, offset: 0 },
        loading: false,
        error: null,
    });
}

beforeEach(() => {
    addStory.mockReset();
    updateSeries.mockReset();
    queries.useSubscriptionState.mockReturnValue({ subscribed: false });
    authorHas([story("work-1", "Harbour")]);
});

describe("SeriesPage", () => {
    it("adds one of the author's stories from the page", async () => {
        // given
        const user = userEvent.setup();
        queries.useSeries.mockReturnValue({ series: seriesWith([]), loading: false, error: null });
        renderWithProviders(<SeriesPage />, { user: owner, route: "/series/series-1" });

        // when
        await user.click(screen.getByRole("button", { name: "Add Harbour to the series" }));

        // then
        expect(addStory).toHaveBeenCalledWith({ seriesId: "series-1", workId: "work-1" });
    });

    it("shows a story already in the series instead of offering to add it", () => {
        // given
        const harbour = story("work-1", "Harbour");
        queries.useSeries.mockReturnValue({ series: seriesWith([harbour]), loading: false, error: null });

        // when
        renderWithProviders(<SeriesPage />, { user: owner, route: "/series/series-1" });

        // then
        expect(screen.getByText("In this series")).toBeInTheDocument();
        expect(screen.queryByRole("button", { name: "Add Harbour to the series" })).not.toBeInTheDocument();
    });

    it("keeps adding and editing away from other readers", () => {
        // given
        queries.useSeries.mockReturnValue({ series: seriesWith([], "someone-else"), loading: false, error: null });

        // when
        renderWithProviders(<SeriesPage />, { user: owner, route: "/series/series-1" });

        // then
        expect(screen.queryByRole("heading", { name: "Add your stories" })).not.toBeInTheDocument();
        expect(screen.queryByRole("button", { name: "Edit the series" })).not.toBeInTheDocument();
        expect(screen.getByText("No parts yet.")).toBeInTheDocument();
    });

    it("explains the reading limit instead of a bare error once it is reached", () => {
        queries.useSeries.mockReturnValue({
            series: null,
            loading: false,
            error: Object.assign(new Error("you have reached today's reading limit, please try again later"), {
                code: "read_limit",
                status: 429,
            }),
        });

        renderWithProviders(<SeriesPage />, { route: "/series/series-1" });

        expect(screen.getByText(/You have reached today’s reading limit/)).toBeInTheDocument();
        expect(screen.queryByText("The series could not be loaded.")).not.toBeInTheDocument();
    });

    it("edits the series from a dialog", async () => {
        // given
        const user = userEvent.setup();
        queries.useSeries.mockReturnValue({ series: seriesWith([]), loading: false, error: null });
        renderWithProviders(<SeriesPage />, { user: owner, route: "/series/series-1" });

        // when
        await user.click(screen.getByRole("button", { name: "Edit the series" }));
        await user.type(screen.getByLabelText("Title"), " Two");
        await user.click(screen.getByRole("button", { name: "Save" }));

        // then
        expect(updateSeries).toHaveBeenCalledWith(
            { id: "series-1", input: { title: "Lanterns Two", summary: "", cover_caption: "", is_complete: false } },
            expect.objectContaining({ onSuccess: expect.any(Function) }),
        );
    });
});

describe("series covers", () => {
    it("shows the cover beside the summary", () => {
        // given
        queries.useSeries.mockReturnValue({
            series: { ...seriesWith([]), cover_image_url: "/uploads/series/lamps.webp" },
            loading: false,
            error: null,
        });

        // when
        const { container } = renderWithProviders(<SeriesPage />, { user: owner, route: "/series/series-1" });

        // then
        expect(container.querySelector('img[src="/uploads/series/lamps.webp"]')).not.toBeNull();
    });

    it("uploads a chosen cover once the series is saved", async () => {
        // given the details save straight away
        const user = userEvent.setup();
        const file = new File(["png"], "lamps.png", { type: "image/png" });
        updateSeries.mockImplementation((_input: unknown, options: { onSuccess: () => void }) => {
            options.onSuccess();
        });
        uploadCover.mockResolvedValue({ image_url: "/uploads/series/lamps.webp" });
        queries.useSeries.mockReturnValue({ series: seriesWith([]), loading: false, error: null });
        const { baseElement } = renderWithProviders(<SeriesPage />, { user: owner, route: "/series/series-1" });
        await user.click(screen.getByRole("button", { name: "Edit the series" }));
        const picker = baseElement.querySelector<HTMLInputElement>("input[type=file]");
        if (picker === null) {
            throw new Error("the cover picker is missing");
        }

        // when
        await user.upload(picker, file);
        await user.click(screen.getByRole("button", { name: "Save" }));

        // then
        expect(uploadCover).toHaveBeenCalledWith({ seriesId: "series-1", file });
    });
});
