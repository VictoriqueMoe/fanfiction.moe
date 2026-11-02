import { screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser, makeWorkSummary } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import type { AppNotification } from "../../types/api";
import { HomePage } from "./HomePage";

const queries = vi.hoisted(() => ({
    useWorkList: vi.fn(),
    useBrowse: vi.fn(),
    useLanguages: vi.fn(),
    useReadingList: vi.fn(),
}));

const notificationQueries = vi.hoisted(() => ({ useNotifications: vi.fn() }));

vi.mock("../../hooks/queries/works", () => queries);
vi.mock("../../hooks/queries/notifications", () => notificationQueries);

function makeNote(id: number, read: boolean): AppNotification {
    return {
        id,
        type: "fanfic_commented",
        reference_id: "story-a",
        reference_type: "fanfic",
        actor: { id: `reader-${id}`, username: `reader${id}`, display_name: "" },
        read,
        created_at: "2026-11-02T10:00:00Z",
        count: 1,
    };
}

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
    queries.useReadingList.mockReturnValue({
        reading: [
            {
                fanfic: makeWorkSummary({ id: "story-a", title: "Story a", chapter_count: 12 }),
                chapter_number: 7,
                updated_at: "2026-11-02T09:00:00Z",
            },
        ],
        loading: false,
        error: null,
    });
    notificationQueries.useNotifications.mockReturnValue({
        list: {
            notifications: [makeNote(1, false), makeNote(2, true), makeNote(3, false), makeNote(4, false)],
            total: 4,
        },
        loading: false,
        error: null,
    });
});

describe("HomePage in the Library look", () => {
    it("leads with the site description when the site has one", () => {
        // when
        renderWithProviders(<HomePage />, { siteInfo: { site_description: "Stories, kept safe." } });

        // then
        expect(screen.getByRole("heading", { level: 1, name: "Stories, kept safe." })).toBeInTheDocument();
    });

    it("falls back to the library's own greeting when the description is empty", () => {
        // when
        renderWithProviders(<HomePage />, { siteInfo: { site_description: "" } });

        // then
        expect(screen.getByRole("heading", { level: 1, name: "The library is open~!" })).toBeInTheDocument();
    });

    it("shows each recently updated story as an index card", () => {
        // when
        renderWithProviders(<HomePage />);

        // then
        const returned = screen.getByRole("region", { name: "Just returned to the shelves" });
        expect(within(returned).getAllByRole("article")).toHaveLength(5);
    });

    it("opens a catalogue drawer for every media type and for original universes", () => {
        // when
        renderWithProviders(<HomePage />);

        // then
        const catalogue = screen.getByRole("region", { name: "The card catalogue" });
        expect(within(catalogue).getByRole("link", { name: /Anime & Manga/ })).toHaveAttribute("href", "/browse/anime");
        expect(within(catalogue).getByRole("link", { name: /Original universes/ })).toHaveAttribute("href", "/browse");
    });

    it("keeps the borrower's card for a signed-in reader, resuming at their chapter", () => {
        // when
        renderWithProviders(<HomePage />, { user: makeSessionUser() });

        // then
        const card = screen.getByRole("region", { name: "Borrower's card" });
        expect(within(card).getByRole("link", { name: "Resume Story a" })).toHaveAttribute(
            "href",
            "/stories/story-a/chapters/7",
        );
    });

    it("pins only the two newest unread notes", () => {
        // when
        renderWithProviders(<HomePage />, { user: makeSessionUser() });

        // then
        const notes = screen.getByRole("region", { name: "Newest notes for you" });
        expect(within(notes).getAllByRole("link", { name: /commented on your story/ })).toHaveLength(2);
        expect(within(notes).queryByRole("link", { name: /reader2/ })).not.toBeInTheDocument();
    });

    it("shows no borrower's card to a visitor who is not signed in", () => {
        // when
        renderWithProviders(<HomePage />);

        // then
        expect(screen.queryByRole("region", { name: "Borrower's card" })).not.toBeInTheDocument();
    });
});

describe("HomePage in the Bookshelf look", () => {
    it("offers the stories a signed-in reader is partway through", () => {
        // when
        renderWithProviders(<HomePage />, { user: makeSessionUser(), theme: { look: "bookshelf" } });

        // then
        const continuing = screen.getByRole("region", { name: "Continue reading" });
        expect(within(continuing).getByRole("link", { name: /Story a/ })).toHaveAttribute(
            "href",
            "/stories/story-a/chapters/7",
        );
    });

    it("shelves every recently updated story as a cover linking to it", () => {
        // when
        renderWithProviders(<HomePage />, { theme: { look: "bookshelf" } });

        // then
        const shelf = screen.getByRole("region", { name: "Newly updated" });
        expect(within(shelf).getByRole("link", { name: "Story e" })).toHaveAttribute("href", "/stories/e");
        expect(within(shelf).getAllByRole("listitem")).toHaveLength(5);
    });

    it("invites a visitor who is not signed in to make an account", () => {
        // when
        renderWithProviders(<HomePage />, { theme: { look: "bookshelf" } });

        // then
        expect(screen.getByRole("link", { name: "Make an account" })).toHaveAttribute("href", "/register");
        expect(screen.queryByRole("region", { name: "Continue reading" })).not.toBeInTheDocument();
    });
});
