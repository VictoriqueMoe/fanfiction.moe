import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import type { StorySelection } from "../../types/api";
import { AdminMoveStoriesPage } from "./AdminMoveStoriesPage";

const queries = vi.hoisted(() => ({ useWranglingStories: vi.fn(), useStoryCharacters: vi.fn() }));
const works = vi.hoisted(() => ({ useCategory: vi.fn(), useBrowse: vi.fn(), useCharacters: vi.fn() }));
const search = vi.hoisted(() => ({ useSiteSearch: vi.fn() }));
const mutations = vi.hoisted(() => ({ useWrangleActions: vi.fn() }));
const workMutations = vi.hoisted(() => ({ useFandomForTitle: vi.fn() }));

vi.mock("../../hooks/queries/wrangling", () => queries);
vi.mock("../../hooks/queries/works", () => works);
vi.mock("../../hooks/queries/search", () => search);
vi.mock("../../hooks/mutations/wrangling", () => mutations);
vi.mock("../../hooks/mutations/works", () => workMutations);

function mutation() {
    return { mutate: vi.fn(), reset: vi.fn(), isPending: false, error: null };
}

let move: ReturnType<typeof mutation>;

function renderPage(route = "/admin/wrangling/fandoms/game/move") {
    return renderWithProviders(<AdminMoveStoriesPage />, {
        user: makeSessionUser(),
        auth: { permissions: ["wrangle_categories"] },
        route,
        path: "/admin/wrangling/fandoms/:categoryId/move",
    });
}

beforeEach(() => {
    move = mutation();
    mutations.useWrangleActions.mockReturnValue({ moveStories: move });
    workMutations.useFandomForTitle.mockReturnValue(mutation());
    works.useCategory.mockReturnValue({ category: { id: "game", name: "M*A*S*H", media_type: "games" } });
    works.useBrowse.mockReturnValue({
        browse: {
            media_types: [
                { slug: "tv", name: "TV" },
                { slug: "games", name: "Games" },
            ],
        },
    });
    works.useCharacters.mockReturnValue({
        characters: [
            { id: "official-hawkeye", name: 'Captain Benjamin Franklin "Hawkeye" Pierce', aliases: ["Hawkeye Pierce"] },
            { id: "official-radar", name: "Radar O'Reilly", aliases: [] },
        ],
    });
    search.useSiteSearch.mockImplementation((query: string, types: string) => ({
        results:
            types === "character"
                ? query === "Radar"
                    ? [{ id: "official-radar", type: "character", title: "Radar O'Reilly" }]
                    : []
                : [{ id: "show", type: "fandom", title: "M*A*S*H", parent_id: "tv", parent_title: "TV" }],
        loading: false,
        fetching: false,
    }));
    queries.useWranglingStories.mockReturnValue({
        list: {
            stories: [
                {
                    id: "swamp",
                    title: "Swamp Tales",
                    status: "published",
                    created_at: "2026-11-20T03:40:31Z",
                    author_username: "NinthFeather",
                    author_display_name: "",
                    characters: ["Hawkeye Pierce", "Radar O'Reilly"],
                },
            ],
            total: 4,
            limit: 20,
            offset: 0,
        },
        loading: false,
        error: null,
    });
    queries.useStoryCharacters.mockImplementation((_id: string, selection: StorySelection | null, target: string) => ({
        list:
            selection === null || target === ""
                ? null
                : {
                      stories: selection.everything ? 4 : 1,
                      characters: [
                          {
                              id: "typed-hawkeye",
                              name: "Hawkeye Pierce",
                              status: "unreviewed",
                              official: false,
                              story_count: 1,
                              likely: ["official-hawkeye"],
                          },
                          {
                              id: "typed-klinger",
                              name: "Maxwell Klinger",
                              status: "unreviewed",
                              official: false,
                              story_count: 1,
                              likely: [],
                          },
                      ],
                  },
        loading: false,
        error: null,
    }));
});

describe("AdminMoveStoriesPage", () => {
    it("moves the chosen story with its characters matched, bringing over the ones left alone", async () => {
        // given
        const user = userEvent.setup();
        renderPage();

        // when
        await user.click(screen.getByRole("checkbox", { name: /Swamp Tales/ }));
        await user.type(screen.getByRole("combobox", { name: "Move them to" }), "M*A*S*H");
        await user.click(screen.getByRole("option", { name: /M\*A\*S\*H.*TV/ }));
        await user.click(screen.getByRole("button", { name: "Move 1 story to M*A*S*H" }));
        await user.click(screen.getByRole("button", { name: "Move" }));

        // then the most likely official Hawkeye is matched for me
        expect(screen.getByText('Matched to Captain Benjamin Franklin "Hawkeye" Pierce')).toBeInTheDocument();
        expect(screen.getByText("Brought over as they are")).toBeInTheDocument();
        expect(move.mutate).toHaveBeenCalledWith(
            {
                categoryId: "game",
                selection: { fanfic_ids: ["swamp"], everything: false, author: "", search: "" },
                targetId: "show",
                characters: [
                    { id: "typed-hawkeye", into_id: "official-hawkeye" },
                    { id: "typed-klinger", into_id: null },
                ],
            },
            expect.objectContaining({ onSuccess: expect.any(Function) }),
        );
    });

    it("lists the most likely match first", async () => {
        // given
        const user = userEvent.setup();
        renderPage();
        await user.click(screen.getByRole("checkbox", { name: /Swamp Tales/ }));
        await user.type(screen.getByRole("combobox", { name: "Move them to" }), "M*A*S*H");
        await user.click(screen.getByRole("option", { name: /M\*A\*S\*H.*TV/ }));

        // when
        await user.click(screen.getByRole("combobox", { name: "Match for Hawkeye Pierce" }));

        // then
        const options = within(screen.getByRole("listbox")).getAllByRole("option");
        expect(options[0]).toHaveTextContent('Captain Benjamin Franklin "Hawkeye" Pierce');
        expect(options[0]).toHaveTextContent("Most likely");
        expect(options[1]).toHaveTextContent("Bring over as they are");
    });

    it("finds any official character by typing part of the name", async () => {
        // given
        const user = userEvent.setup();
        renderPage();
        await user.click(screen.getByRole("checkbox", { name: /Swamp Tales/ }));
        await user.type(screen.getByRole("combobox", { name: "Move them to" }), "M*A*S*H");
        await user.click(screen.getByRole("option", { name: /M\*A\*S\*H.*TV/ }));

        // when
        await user.type(screen.getByRole("combobox", { name: "Match for Maxwell Klinger" }), "Radar");
        await user.click(screen.getByRole("option", { name: /Radar O'Reilly/ }));
        await user.click(screen.getByRole("button", { name: "Move 1 story to M*A*S*H" }));
        await user.click(screen.getByRole("button", { name: "Move" }));

        // then
        expect(move.mutate).toHaveBeenCalledWith(
            expect.objectContaining({
                characters: [
                    { id: "typed-hawkeye", into_id: "official-hawkeye" },
                    { id: "typed-klinger", into_id: "official-radar" },
                ],
            }),
            expect.anything(),
        );
    });

    it("moves every story by one writer at once", async () => {
        // given
        const user = userEvent.setup();
        renderPage("/admin/wrangling/fandoms/game/move?author=NinthFeather");

        // when
        await user.click(screen.getByRole("button", { name: "Choose all 4" }));
        await user.type(screen.getByRole("combobox", { name: "Move them to" }), "M*A*S*H");
        await user.click(screen.getByRole("option", { name: /M\*A\*S\*H.*TV/ }));
        await user.click(screen.getByRole("button", { name: "Move 4 stories to M*A*S*H" }));
        await user.click(screen.getByRole("button", { name: "Move" }));

        // then
        expect(screen.getByText("Only stories by NinthFeather.")).toBeInTheDocument();
        expect(move.mutate).toHaveBeenCalledWith(
            expect.objectContaining({
                selection: { fanfic_ids: [], everything: true, author: "NinthFeather", search: "" },
            }),
            expect.anything(),
        );
    });
});
