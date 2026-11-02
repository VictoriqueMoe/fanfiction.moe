import { screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeWorkSummary } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import { HomePage } from "./HomePage";

const queries = vi.hoisted(() => ({ useWorkList: vi.fn(), useBrowse: vi.fn(), useLanguages: vi.fn() }));

vi.mock("../../hooks/queries/works", () => queries);

beforeEach(() => {
    queries.useWorkList.mockReturnValue({
        list: {
            fanfics: ["a", "b", "c", "d", "e"].map(id => makeWorkSummary({ id, title: `Story ${id}` })),
            total: 5,
            limit: 20,
            offset: 0,
        },
        loading: false,
        fetching: false,
        error: null,
        refetch: vi.fn(),
    });
    queries.useBrowse.mockReturnValue({
        browse: {
            media_types: [{ slug: "anime", name: "Anime & Manga", category_count: 1, story_count: 5 }],
            universes: { slug: "universes", name: "Original universes", category_count: 0, story_count: 0 },
        },
        loading: false,
        error: null,
        refetch: vi.fn(),
    });
    queries.useLanguages.mockReturnValue({ languages: [{ code: "en", name: "English" }], loading: false, error: null });
});

describe("HomePage", () => {
    it("leads with the site description when the site has one", () => {
        // when
        renderWithProviders(<HomePage />, { siteInfo: { site_description: "Stories, kept safe." } });

        // then
        expect(screen.getByRole("heading", { level: 1, name: "Stories, kept safe." })).toBeInTheDocument();
    });

    it("falls back to the archive's own promise when the description is empty", () => {
        // when
        renderWithProviders(<HomePage />, { siteInfo: { site_description: "" } });

        // then
        expect(
            screen.getByRole("heading", { level: 1, name: "A fanfiction archive that keeps your stories yours." }),
        ).toBeInTheDocument();
    });

    it("shows the four most recently updated stories", () => {
        // when
        renderWithProviders(<HomePage />);

        // then
        const recent = screen.getByRole("region", { name: "Recently updated" });
        expect(within(recent).getAllByRole("article")).toHaveLength(4);
    });

    it("offers every media type to browse", () => {
        // when
        renderWithProviders(<HomePage />);

        // then
        const media = screen.getByRole("navigation", { name: "Media types" });
        expect(within(media).getByRole("link", { name: "Anime & Manga" })).toHaveAttribute("href", "/browse/anime");
    });
});
