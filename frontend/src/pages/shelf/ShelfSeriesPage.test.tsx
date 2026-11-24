import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import type { Series, SeriesList } from "../../types/api";
import { ShelfSeriesPage } from "./ShelfSeriesPage";

const queries = vi.hoisted(() => ({ useUserSeries: vi.fn() }));
const create = vi.hoisted(() => vi.fn());

vi.mock("../../hooks/queries/shelf", () => queries);
vi.mock("../../hooks/mutations/shelf", () => ({
    useCreateSeries: () => ({ mutate: create, isPending: false, error: null }),
    useUploadSeriesCover: () => ({ mutateAsync: vi.fn(), isPending: false, error: null }),
}));

function series(title: string): Series {
    return {
        id: `series-${title}`,
        author: { id: "me", username: "me", display_name: "Me" },
        title,
        summary: "Three summers at the harbour.",
        is_complete: true,
        story_count: 3,
        hidden_count: 0,
        created_at: "2026-11-01T10:00:00Z",
        updated_at: "2026-11-08T10:00:00Z",
    };
}

function listOf(entries: Series[]): SeriesList {
    return { series: entries, total: entries.length, limit: 20, offset: 0 };
}

beforeEach(() => {
    create.mockReset();
    queries.useUserSeries.mockReturnValue({ list: listOf([series("Lanterns")]), loading: false, error: null });
});

describe("ShelfSeriesPage", () => {
    it("lists each series with its summary, size and state", () => {
        // when
        renderWithProviders(<ShelfSeriesPage />, { user: makeSessionUser(), route: "/shelf/series" });

        // then
        expect(screen.getByRole("link", { name: "Lanterns" })).toHaveAttribute("href", "/series/series-Lanterns");
        expect(screen.getByText("Three summers at the harbour.")).toBeInTheDocument();
        expect(screen.getByText("3 stories")).toBeInTheDocument();
        expect(screen.getByText("Complete")).toBeInTheDocument();
    });

    it("explains what a series is when there are none", () => {
        // given
        queries.useUserSeries.mockReturnValue({ list: listOf([]), loading: false, error: null });

        // when
        renderWithProviders(<ShelfSeriesPage />, { user: makeSessionUser(), route: "/shelf/series" });

        // then
        expect(screen.getByText(/You have not started a series yet/)).toBeInTheDocument();
    });

    it("starts a series from the dialog", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<ShelfSeriesPage />, { user: makeSessionUser(), route: "/shelf/series" });

        // when
        await user.click(screen.getByRole("button", { name: "Start a series" }));
        await user.type(screen.getByLabelText("Title"), "Harbour");
        await user.click(screen.getByRole("button", { name: "Start the series" }));

        // then
        expect(create).toHaveBeenCalledWith(
            { title: "Harbour", summary: "", cover_caption: "", is_complete: false },
            expect.objectContaining({ onSuccess: expect.any(Function) }),
        );
    });
});
