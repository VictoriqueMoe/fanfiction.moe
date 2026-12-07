import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeAnnouncement, makeSessionUser, makeWorkSummary } from "../../test-utils/fixtures";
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
const announcementQueries = vi.hoisted(() => ({ useLatestAnnouncement: vi.fn() }));
const forgetReading = vi.hoisted(() => ({ mutate: vi.fn(), isPending: false, error: null }));

vi.mock("../../hooks/queries/works", () => queries);
vi.mock("../../hooks/mutations/works", () => ({ useForgetReading: () => forgetReading }));
vi.mock("../../hooks/queries/notifications", () => notificationQueries);
vi.mock("../../hooks/queries/announcements", () => announcementQueries);

function makeNote(id: number): AppNotification {
    return {
        id,
        type: "fanfic_commented",
        reference_id: "story-a",
        reference_type: "fanfic",
        actor: { id: `reader-${id}`, username: `reader${id}`, display_name: "" },
        read: false,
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
            media_types: [
                { slug: "anime", name: "Anime & Manga", category_count: 1, story_count: 5 },
                { slug: "other", name: "Other", category_count: 3, story_count: 4 },
            ],
            universes: { slug: "universe", name: "Original universes", category_count: 0, story_count: 0 },
            no_fandom: { slug: "no-fandom", name: "No fandom", category_count: 0, story_count: 2 },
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
                read_through: 6,
                updated_at: "2026-11-02T09:00:00Z",
            },
        ],
        loading: false,
        error: null,
    });
    notificationQueries.useNotifications.mockReturnValue({
        list: {
            notifications: [makeNote(1), makeNote(3), makeNote(4)],
            total: 3,
        },
        loading: false,
        error: null,
    });
    announcementQueries.useLatestAnnouncement.mockReturnValue({ announcement: null, loading: false, error: null });
});

describe("HomePage", () => {
    it("pins the newest announcement until the reader dismisses it", async () => {
        // given
        const user = userEvent.setup();
        announcementQueries.useLatestAnnouncement.mockReturnValue({
            announcement: makeAnnouncement({ title: "Doors open" }),
            loading: false,
            error: null,
        });
        renderWithProviders(<HomePage />);

        // when
        const note = screen.getByRole("region", { name: "Doors open" });

        // then
        expect(within(note).getByText("New announcement")).toBeInTheDocument();
        expect(within(note).getByRole("link", { name: "Doors open" })).toHaveAttribute(
            "href",
            "/announcements/announcement-1",
        );

        // when
        await user.click(within(note).getByRole("button", { name: "Dismiss" }));

        // then
        expect(screen.queryByRole("region", { name: "Doors open" })).not.toBeInTheDocument();
    });

    it("shows no announcement note when nothing has been announced", () => {
        // when
        renderWithProviders(<HomePage />);

        // then
        expect(screen.queryByText("New announcement")).not.toBeInTheDocument();
    });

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

    it("tells a reader who has reached the reading limit why the shelf is empty", () => {
        queries.useWorkList.mockReturnValue({
            list: null,
            loading: false,
            fetching: false,
            error: Object.assign(new Error("you have reached today's reading limit, please try again later"), {
                code: "read_limit",
            }),
            refetch: vi.fn(),
        });

        renderWithProviders(<HomePage />);

        const returned = screen.getByRole("region", { name: "Just returned to the shelves" });
        expect(within(returned).getByText(/You have reached today’s reading limit/)).toBeInTheDocument();
        expect(within(returned).queryByText("The shelves are empty. Post the first story.")).not.toBeInTheDocument();
    });

    it("says the stories could not be loaded when the list fails for another reason", () => {
        queries.useWorkList.mockReturnValue({
            list: null,
            loading: false,
            fetching: false,
            error: new Error(""),
            refetch: vi.fn(),
        });

        renderWithProviders(<HomePage />);

        const returned = screen.getByRole("region", { name: "Just returned to the shelves" });
        expect(within(returned).getByText("The stories could not be loaded.")).toBeInTheDocument();
    });

    it("opens a catalogue drawer for every media type and for original universes", () => {
        // when
        renderWithProviders(<HomePage />);

        // then
        const catalogue = screen.getByRole("region", { name: "The card catalogue" });
        expect(within(catalogue).getByRole("link", { name: /Anime & Manga/ })).toHaveAttribute("href", "/browse/anime");
        expect(within(catalogue).getByRole("link", { name: /Original universes/ })).toHaveAttribute(
            "href",
            "/browse/universes",
        );
    });

    it("counts the fandoms filed under Other, and the stories with no fandom in a drawer of their own", () => {
        // when
        renderWithProviders(<HomePage />);

        // then
        const catalogue = screen.getByRole("region", { name: "The card catalogue" });
        expect(within(catalogue).getByRole("link", { name: /Other/ })).toHaveTextContent("3 fandoms");
        expect(within(catalogue).getByRole("link", { name: /Other/ })).toHaveAttribute("href", "/browse/other");
        expect(within(catalogue).getByRole("link", { name: /No fandom/ })).toHaveTextContent("2 stories");
        expect(within(catalogue).getByRole("link", { name: /No fandom/ })).toHaveAttribute("href", "/browse/no-fandom");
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
        expect(within(card).getByRole("link", { name: "Every story in progress" })).toHaveAttribute(
            "href",
            "/shelf/reading",
        );
    });

    it("resumes after the last ticked chapter when the reader went back to an earlier one", () => {
        // given
        queries.useReadingList.mockReturnValue({
            reading: [
                {
                    fanfic: makeWorkSummary({ id: "story-a", title: "Story a", chapter_count: 12 }),
                    chapter_number: 2,
                    read_through: 4,
                    updated_at: "2026-11-02T09:00:00Z",
                },
            ],
            loading: false,
            error: null,
        });

        // when
        renderWithProviders(<HomePage />, { user: makeSessionUser() });

        // then
        const card = screen.getByRole("region", { name: "Borrower's card" });
        expect(within(card).getByRole("link", { name: "Resume Story a" })).toHaveAttribute(
            "href",
            "/stories/story-a/chapters/5",
        );
        expect(within(card).getByText("Chapter 5 of 12", { exact: false })).toBeInTheDocument();
    });

    it("lets a reader close a story on the borrower's card, marking it unread", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<HomePage />, { user: makeSessionUser() });
        const card = screen.getByRole("region", { name: "Borrower's card" });

        // when
        await user.click(within(card).getByRole("button", { name: "Close Story a" }));

        // then
        expect(forgetReading.mutate).toHaveBeenCalledWith("story-a");
    });

    it("pins only the two newest unread notes", () => {
        // when
        renderWithProviders(<HomePage />, { user: makeSessionUser() });

        // then the server is asked for unread notes, and only two are pinned
        expect(notificationQueries.useNotifications).toHaveBeenCalledWith(
            "unread",
            { offset: 0, limit: 20, search: "" },
            true,
        );
        const notes = screen.getByRole("region", { name: "Newest notes for you" });
        expect(within(notes).getAllByRole("link", { name: /commented on your story/ })).toHaveLength(2);
        expect(within(notes).queryByRole("link", { name: /reader4/ })).not.toBeInTheDocument();
    });

    it("shows no borrower's card to a visitor who is not signed in", () => {
        // when
        renderWithProviders(<HomePage />);

        // then
        expect(screen.queryByRole("region", { name: "Borrower's card" })).not.toBeInTheDocument();
    });
});
