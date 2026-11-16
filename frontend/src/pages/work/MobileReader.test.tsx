import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { DEFAULT_READER_SETTINGS } from "../../domain/readerSettings";
import { makeWorkSummary } from "../../test-utils/fixtures/works";
import { renderWithProviders } from "../../test-utils/render";
import type { WorkDetail } from "../../types/api";
import { MobileReader } from "./MobileReader";

vi.mock("../../hooks/queries/works", () => ({ useChapter: () => ({ chapter: null, loading: false, error: null }) }));
vi.mock("../../components/CommentsSection/CommentsSection", () => ({ CommentsSection: () => null }));
vi.mock("./ChapterText", () => ({ ChapterText: () => <p>The chapter text</p> }));

const work: WorkDetail = {
    ...makeWorkSummary({ id: "w-1", title: "Rain over the Archive" }),
    notes: "Thank you for reading.",
    allow_download: false,
    allow_kudos: true,
    chapters: [
        { id: "c-1", chapter_number: 1, title: "Rain", word_count: 900, comment_count: 2, waiting_pictures: 0 },
        { id: "c-2", chapter_number: 2, title: "Lanterns", word_count: 1200, comment_count: 0, waiting_pictures: 0 },
    ],
    reading_progress: 0,
    read_through: 0,
    viewer_blocked: false,
    viewer_kudos: false,
    viewer_subscribed: false,
    series: [],
    inspired_by: [],
    inspired: [],
    can_edit: false,
    can_add_chapter: false,
};

function renderReader(update = vi.fn()) {
    renderWithProviders(
        <MobileReader
            work={work}
            current={1}
            entire={false}
            isAuthor={false}
            canEdit={false}
            signedIn={false}
            settings={{ ...DEFAULT_READER_SETTINGS, layout: "scroll" }}
            update={update}
        />,
    );

    return update;
}

describe("MobileReader", () => {
    it("keeps the top bar to the story, the chapter and one menu button", () => {
        // when
        renderReader();

        // then
        const bar = screen.getByRole("banner");
        expect(within(bar).getByRole("link", { name: "Rain over the Archive" })).toHaveAttribute(
            "href",
            "/stories/w-1",
        );
        expect(within(bar).getByText(/Rain$/)).toBeInTheDocument();
        expect(within(bar).getByRole("link", { name: "Back to the story" })).toHaveAttribute("href", "/stories/w-1");
        expect(within(bar).getAllByRole("button")).toHaveLength(1);
        expect(screen.getByText("The chapter text")).toBeInTheDocument();
    });

    it("puts the reading tools in the menu", async () => {
        // given
        const user = userEvent.setup();
        renderReader();

        // when
        await user.click(screen.getByRole("button", { name: "Menu" }));

        // then
        const menu = screen.getByRole("dialog", { name: "Reading menu" });
        expect(within(menu).getByRole("button", { name: "Contents" })).toBeInTheDocument();
        expect(within(menu).getByRole("button", { name: "How it reads" })).toBeInTheDocument();
        expect(within(menu).getByRole("button", { name: "Author’s note" })).toBeInTheDocument();
        expect(within(menu).getByRole("link", { name: "Comments 2" })).toHaveAttribute("href", "#comments");
    });

    it("opens the contents from the menu and comes back", async () => {
        // given
        const user = userEvent.setup();
        renderReader();
        await user.click(screen.getByRole("button", { name: "Menu" }));

        // when
        await user.click(screen.getByRole("button", { name: "Contents" }));

        // then
        const contents = screen.getByRole("dialog", { name: "Contents" });
        expect(within(contents).getByRole("link", { name: /Lanterns/ })).toBeInTheDocument();

        // when
        await user.click(within(contents).getByRole("button", { name: "‹ Back" }));

        // then
        expect(screen.getByRole("dialog", { name: "Reading menu" })).toBeInTheDocument();
    });

    it("switches to turning pages and closes the menu", async () => {
        // given
        const user = userEvent.setup();
        const update = renderReader();
        await user.click(screen.getByRole("button", { name: "Menu" }));

        // when
        await user.click(screen.getByRole("button", { name: "Turn pages instead" }));

        // then
        expect(update).toHaveBeenCalledWith({ layout: "pages" });
        expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    });
});
