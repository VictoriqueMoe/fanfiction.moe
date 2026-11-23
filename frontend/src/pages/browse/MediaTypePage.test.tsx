import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes, useLocation } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import type { CategorySummary, MediaTypeCategories } from "../../types/api";
import { MediaTypePage } from "./MediaTypePage";

const works = vi.hoisted(() => ({ useMediaTypeCategories: vi.fn() }));

vi.mock("../../hooks/queries/works", () => works);

function fandom(name: string, overrides: Partial<CategorySummary> = {}): CategorySummary {
    return {
        id: `id-${name}`,
        name,
        status: "reviewed",
        aliases: [],
        story_count: 3,
        hidden_count: 0,
        follower_count: 0,
        ...overrides,
    };
}

function listingOf(categories: CategorySummary[], total = categories.length): MediaTypeCategories {
    return {
        media_type: { slug: "anime", name: "Anime & Manga", category_count: 1804, story_count: 8401, hidden_count: 0 },
        categories,
        total,
        limit: 20,
        offset: 0,
    };
}

function Address() {
    const { search } = useLocation();

    return <p data-testid="address">{search}</p>;
}

function renderPage(route: string) {
    renderWithProviders(
        <Routes>
            <Route
                path="/browse/:mediaType"
                element={
                    <>
                        <MediaTypePage />
                        <Address />
                    </>
                }
            />
        </Routes>,
        { route },
    );
}

beforeEach(() => {
    works.useMediaTypeCategories.mockReturnValue({
        listing: listingOf(
            [fandom("Gosick"), fandom("Spice and Wolf", { status: "unreviewed", story_count: 1 })],
            1804,
        ),
        loading: false,
        error: null,
    });
});

describe("MediaTypePage", () => {
    it("shows the totals for the whole media type and one page of fandoms", () => {
        // when
        renderPage("/browse/anime");

        // then
        expect(screen.getByText("1,804 fandoms, 8,401 stories")).toBeInTheDocument();
        expect(screen.getByRole("link", { name: "Gosick" })).toHaveAttribute("href", "/categories/id-Gosick");
        expect(screen.getByText("new")).toBeInTheDocument();
        expect(screen.getByText(/1 to 20 of 1,804/)).toBeInTheDocument();
    });

    it("says what belongs under Other before its totals", () => {
        // given
        works.useMediaTypeCategories.mockReturnValue({
            listing: {
                ...listingOf([fandom("The Magnus Archives")]),
                media_type: { slug: "other", name: "Other", category_count: 12, story_count: 14, hidden_count: 0 },
            },
            loading: false,
            error: null,
        });

        // when
        renderPage("/browse/other");

        // then
        expect(
            screen.getByText(
                "Fandoms that fit none of the other kinds, such as podcasts, VTubers, myths and religions, and real people. 12 fandoms, 14 stories.",
            ),
        ).toBeInTheDocument();
    });

    it("opens on most stories first with every letter", () => {
        // when
        renderPage("/browse/anime");

        // then
        expect(works.useMediaTypeCategories).toHaveBeenCalledWith("anime", {
            offset: 0,
            limit: 20,
            search: "",
            letter: "",
            sort: "popular",
            direction: "desc",
        });
        expect(screen.getByRole("link", { name: "All" })).toHaveAttribute("aria-current", "true");
    });

    it("filters by the letter in the address and ignores one it does not have", () => {
        // when
        renderPage("/browse/anime?letter=G&sort=name");

        // then
        expect(works.useMediaTypeCategories).toHaveBeenCalledWith(
            "anime",
            expect.objectContaining({ letter: "G", sort: "name" }),
        );
        expect(screen.getByRole("link", { name: "G" })).toHaveAttribute("aria-current", "true");

        // when
        works.useMediaTypeCategories.mockClear();
        renderPage("/browse/anime?letter=gg");

        // then
        expect(works.useMediaTypeCategories).toHaveBeenCalledWith("anime", expect.objectContaining({ letter: "" }));
    });

    it("starts again from the first page when a letter is picked", () => {
        // when
        renderPage("/browse/anime?page=4&sort=name");

        // then
        expect(screen.getByRole("link", { name: "G" })).toHaveAttribute("href", "/browse/anime?sort=name&letter=G");
    });

    it("offers every order the catalogue can sort by", () => {
        // when
        renderPage("/browse/anime");

        // then
        expect(
            within(screen.getByLabelText("Sort by"))
                .getAllByRole("option")
                .map(option => option.textContent),
        ).toEqual(["Stories", "Followers", "Name", "Date added"]);
    });

    it("shows how many follow a fandom only when someone does", () => {
        // given
        works.useMediaTypeCategories.mockReturnValue({
            listing: listingOf([fandom("Gosick", { follower_count: 12 }), fandom("Spice and Wolf")]),
            loading: false,
            error: null,
        });

        // when
        renderPage("/browse/anime");

        // then
        expect(screen.getByText("12 followers")).toBeInTheDocument();
        expect(screen.getAllByText(/followers?$/)).toHaveLength(1);
    });

    it("says how many stories in a fandom are hidden from the reader", () => {
        // given
        works.useMediaTypeCategories.mockReturnValue({
            listing: listingOf([
                fandom("X-Men", { story_count: 0, hidden_count: 1 }),
                fandom("Gosick", { story_count: 2, hidden_count: 1 }),
            ]),
            loading: false,
            error: null,
        });

        // when
        renderPage("/browse/anime");

        // then
        const rows = within(screen.getByRole("list", { name: "Fandoms" })).getAllByRole("listitem");
        expect(within(rows[0]).getByText("1 hidden")).toBeInTheDocument();
        expect(rows[0]).not.toHaveTextContent("0");
        expect(rows[1]).toHaveTextContent("2 stories, 1 hidden");
    });

    it("sorts names from A to Z unless asked otherwise", async () => {
        // given
        const user = userEvent.setup();
        renderPage("/browse/anime?page=4");

        // when
        await user.selectOptions(screen.getByLabelText("Sort by"), "name");

        // then
        expect(screen.getByTestId("address")).toHaveTextContent("?sort=name");
        expect(works.useMediaTypeCategories).toHaveBeenLastCalledWith(
            "anime",
            expect.objectContaining({ sort: "name", direction: "asc" }),
        );
    });

    it("turns a sort round from the order control", async () => {
        // given
        const user = userEvent.setup();
        renderPage("/browse/anime");

        // when
        await user.selectOptions(screen.getByLabelText("Order"), "asc");

        // then
        expect(screen.getByTestId("address")).toHaveTextContent("?dir=asc");
        expect(works.useMediaTypeCategories).toHaveBeenLastCalledWith(
            "anime",
            expect.objectContaining({ sort: "popular", direction: "asc" }),
        );
    });

    it("says how to reach the fandoms past the last page", () => {
        // when
        renderPage("/browse/anime");

        // then
        expect(screen.getByText(/Lists stop at 1,020 fandoms/)).toBeInTheDocument();
    });

    it("does not claim a letter is empty while the next one loads", () => {
        // given the previous letter's empty result still showing
        works.useMediaTypeCategories.mockReturnValue({
            listing: listingOf([]),
            loading: false,
            placeholder: true,
            error: null,
        });

        // when
        renderPage("/browse/anime?letter=G");

        // then
        expect(screen.queryByText(/No fandoms here yet/)).not.toBeInTheDocument();
    });

    it("offers to add a fandom when a letter has none", () => {
        // given
        works.useMediaTypeCategories.mockReturnValue({ listing: listingOf([]), loading: false, error: null });

        // when
        renderPage("/browse/anime?letter=Q");

        // then
        expect(screen.getByText(/No fandoms here yet/)).toBeInTheDocument();
        expect(screen.getByRole("link", { name: "post a story" })).toHaveAttribute("href", "/stories/new");
    });
});
