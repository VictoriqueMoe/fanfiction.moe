import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { makeWorkSummary } from "../../test-utils/fixtures/works";
import { renderWithProviders } from "../../test-utils/render";
import type { FanficSeries, WorkDetail } from "../../types/api";
import { LibraryStory } from "./LibraryStory";

const markRead = vi.hoisted(() => ({ mutate: vi.fn(), isPending: false, error: null }));
const markUnread = vi.hoisted(() => ({ mutate: vi.fn(), isPending: false, error: null }));

vi.mock("../../hooks/queries/works", () => ({
    useLanguages: () => ({ languages: [] }),
    useInspiredWorks: () => ({ list: null, error: null }),
}));
vi.mock("../../hooks/mutations/works", () => ({ useMarkRead: () => markRead, useMarkUnread: () => markUnread }));
vi.mock("./StoryActions", () => ({ StoryActions: () => null }));

const CHAPTERS = [
    { id: "ch-1", chapter_number: 1, title: "Small Hours", word_count: 618, comment_count: 0, waiting_pictures: 0 },
    { id: "ch-2", chapter_number: 2, title: "The Key", word_count: 802, comment_count: 0, waiting_pictures: 0 },
    { id: "ch-3", chapter_number: 3, title: "Lanterns", word_count: 700, comment_count: 0, waiting_pictures: 0 },
];

function storyIn(series: FanficSeries[], allowKudos = true): WorkDetail {
    return {
        ...makeWorkSummary({ status: "draft" }),
        notes: "",
        allow_download: false,
        allow_kudos: allowKudos,
        chapters: [],
        reading_progress: 0,
        read_through: 0,
        viewer_blocked: false,
        viewer_kudos: false,
        viewer_subscribed: false,
        series,
        inspired_by: [],
        can_edit: false,
        can_add_chapter: false,
    };
}

describe("LibraryStory", () => {
    it("says which part of a series the story is", () => {
        // when
        renderWithProviders(
            <LibraryStory work={storyIn([{ id: "series-1", title: "Lanterns", position: 2, part_count: 5 }])} />,
        );

        // then
        const entry = within(screen.getByRole("list", { name: "Series this story is in" })).getByRole("listitem");
        expect(entry).toHaveTextContent("This story is part 2 of 5 in the series Lanterns");
        expect(within(entry).getByRole("link", { name: "Lanterns" })).toHaveAttribute("href", "/series/series-1");
    });

    it("links each genre to the stories in that genre", () => {
        // given
        const work = { ...storyIn([]), genres: ["Mystery", "Romance"] };

        // when
        renderWithProviders(<LibraryStory work={work} />);

        // then
        expect(screen.getByRole("link", { name: "Mystery" })).toHaveAttribute("href", "/search?genre=Mystery");
        expect(screen.getByRole("link", { name: "Romance" })).toHaveAttribute("href", "/search?genre=Romance");
    });

    it("stamps a link-only story for its writer and shows readers only who wrote it", () => {
        // given
        const work = { ...storyIn([]), visibility: "unlisted" as const };
        const writer = makeSessionUser({ id: work.author?.id });

        // when
        const { unmount } = renderWithProviders(<LibraryStory work={work} />, {
            user: makeSessionUser({ id: "a-reader" }),
        });
        const forReader = screen.getByRole("article").textContent;
        unmount();
        renderWithProviders(<LibraryStory work={work} />, { user: writer });

        // then
        expect(forReader).toContain("by Victorique");
        expect(forReader).not.toContain("link only");
        expect(screen.getByText("link only")).toBeInTheDocument();
    });

    it("says nothing about series when the story is in none", () => {
        // when
        renderWithProviders(<LibraryStory work={storyIn([])} />);

        // then
        expect(screen.queryByRole("list", { name: "Series this story is in" })).not.toBeInTheDocument();
    });

    it("shows the kudos count on the book card while the writer allows kudos", () => {
        // when
        renderWithProviders(<LibraryStory work={storyIn([])} />);

        // then
        expect(
            within(screen.getByRole("complementary", { name: "About this story" })).getByText("Kudos"),
        ).toBeInTheDocument();
    });

    it("puts an Edit link beside each chapter for someone who may edit the story", () => {
        // given
        const work: WorkDetail = {
            ...storyIn([]),
            can_edit: true,
            chapters: [
                {
                    id: "ch-1",
                    chapter_number: 1,
                    title: "Small Hours",
                    word_count: 618,
                    comment_count: 0,
                    waiting_pictures: 0,
                },
                {
                    id: "ch-2",
                    chapter_number: 2,
                    title: "The Key",
                    word_count: 802,
                    comment_count: 0,
                    waiting_pictures: 0,
                },
            ],
        };

        // when
        renderWithProviders(<LibraryStory work={work} />);

        // then
        const contents = within(screen.getByRole("navigation", { name: "Contents" }));
        expect(contents.getByRole("link", { name: "Edit chapter 1" })).toHaveAttribute(
            "href",
            `/stories/${work.id}/chapters/1/edit`,
        );
        expect(contents.getByRole("link", { name: "Edit chapter 2" })).toHaveAttribute(
            "href",
            `/stories/${work.id}/chapters/2/edit`,
        );
    });

    it("shows no chapter Edit links to readers", () => {
        // given
        const work: WorkDetail = {
            ...storyIn([]),
            chapters: [
                {
                    id: "ch-1",
                    chapter_number: 1,
                    title: "Small Hours",
                    word_count: 618,
                    comment_count: 0,
                    waiting_pictures: 0,
                },
            ],
        };

        // when
        renderWithProviders(<LibraryStory work={work} />);

        // then
        expect(screen.queryByRole("link", { name: "Edit chapter 1" })).not.toBeInTheDocument();
    });

    it("lets a reader mark every chapter up to one as read, but only on chapters not read yet", async () => {
        // given
        const user = userEvent.setup();
        const work: WorkDetail = { ...storyIn([]), chapters: CHAPTERS, reading_progress: 2, read_through: 1 };
        renderWithProviders(<LibraryStory work={work} />, { user: makeSessionUser() });
        const contents = within(screen.getByRole("navigation", { name: "Contents" }));

        // when
        await user.click(contents.getByRole("button", { name: "Read up to here, chapter 3" }));

        // then
        expect(contents.queryByRole("button", { name: "Read up to here, chapter 1" })).not.toBeInTheDocument();
        expect(contents.getByRole("button", { name: "Read up to here, chapter 2" })).toBeInTheDocument();
        expect(markRead.mutate).toHaveBeenCalledWith({ workId: work.id, chapterNumber: 3 });
    });

    it("lets a reader untick a read chapter and every one after it", async () => {
        // given
        const user = userEvent.setup();
        const work: WorkDetail = { ...storyIn([]), chapters: CHAPTERS, reading_progress: 3, read_through: 2 };
        renderWithProviders(<LibraryStory work={work} />, { user: makeSessionUser() });
        const contents = within(screen.getByRole("navigation", { name: "Contents" }));

        // when
        await user.click(contents.getByRole("button", { name: "Mark unread from here, chapter 2" }));

        // then
        expect(contents.getByRole("button", { name: "Mark unread from here, chapter 1" })).toBeInTheDocument();
        expect(contents.queryByRole("button", { name: "Mark unread from here, chapter 3" })).not.toBeInTheDocument();
        expect(markUnread.mutate).toHaveBeenCalledWith({ workId: work.id, chapterNumber: 2 });
    });

    it("offers no Read up to here or Mark unread to someone signed out", () => {
        // when
        renderWithProviders(
            <LibraryStory work={{ ...storyIn([]), chapters: CHAPTERS, reading_progress: 2, read_through: 1 }} />,
        );

        // then
        expect(screen.queryByRole("button", { name: /Read up to here/ })).not.toBeInTheDocument();
        expect(screen.queryByRole("button", { name: /Mark unread from here/ })).not.toBeInTheDocument();
    });

    it("tells a reader who has read every chapter that they have read the story", () => {
        // when
        renderWithProviders(
            <LibraryStory work={{ ...storyIn([]), chapters: CHAPTERS, reading_progress: 3, read_through: 3 }} />,
            { user: makeSessionUser() },
        );

        // then
        expect(within(screen.getByRole("article")).getByText("Read")).toBeInTheDocument();
        expect(screen.queryByRole("button", { name: /Read up to here/ })).not.toBeInTheDocument();
    });

    it("leaves the kudos count off the book card when the writer has turned kudos off", () => {
        // when
        renderWithProviders(<LibraryStory work={storyIn([], false)} />);

        // then
        expect(
            within(screen.getByRole("complementary", { name: "About this story" })).queryByText("Kudos"),
        ).not.toBeInTheDocument();
    });
});
