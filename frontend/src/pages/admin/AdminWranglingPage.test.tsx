import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import type { WranglingCategory } from "../../types/api";
import { AdminWranglingPage } from "./AdminWranglingPage";

const queries = vi.hoisted(() => ({
    useWranglingCategories: vi.fn(),
    useWranglingCharacters: vi.fn(),
}));
const works = vi.hoisted(() => ({ useBrowse: vi.fn(), useCharacters: vi.fn() }));
const search = vi.hoisted(() => ({ useSiteSearch: vi.fn() }));
const mutations = vi.hoisted(() => ({ useWrangleActions: vi.fn() }));

vi.mock("../../hooks/queries/wrangling", () => queries);
vi.mock("../../hooks/queries/works", () => works);
vi.mock("../../hooks/queries/search", () => search);
vi.mock("../../hooks/mutations/wrangling", () => mutations);

function mutation() {
    return { mutate: vi.fn(), reset: vi.fn(), isPending: false, error: null };
}

function fandom(overrides: Partial<WranglingCategory> = {}): WranglingCategory {
    return {
        id: "mash",
        name: "M*A*S*H",
        media_type: "games",
        status: "reviewed",
        created_by: "",
        created_at: "2026-11-20T03:40:21Z",
        story_count: 4,
        similar: [],
        ...overrides,
    };
}

let actions: Record<string, ReturnType<typeof mutation>>;

function showing(categories: WranglingCategory[]) {
    queries.useWranglingCategories.mockReturnValue({
        list: { categories, total: categories.length, limit: 20, offset: 0 },
        loading: false,
        error: null,
    });
}

function renderPage() {
    return renderWithProviders(<AdminWranglingPage />, {
        user: makeSessionUser(),
        auth: { permissions: ["wrangle_categories"] },
        route: "/admin/wrangling",
    });
}

beforeEach(() => {
    actions = Object.fromEntries(
        [
            "approveCategory",
            "renameCategory",
            "setMediaType",
            "mergeCategory",
            "rejectCategory",
            "approveCharacter",
            "renameCharacter",
            "moveCharacter",
            "mergeCharacter",
            "rejectCharacter",
        ].map(name => [name, mutation()]),
    );
    mutations.useWrangleActions.mockReturnValue(actions);
    queries.useWranglingCharacters.mockReturnValue({ list: null, loading: false, error: null });
    works.useBrowse.mockReturnValue({
        browse: {
            media_types: [
                { slug: "tv", name: "TV" },
                { slug: "games", name: "Games" },
            ],
        },
    });
    works.useCharacters.mockReturnValue({ characters: [] });
    search.useSiteSearch.mockReturnValue({ results: [], loading: false, fetching: false });
    showing([fandom()]);
});

describe("AdminWranglingPage", () => {
    it("does not call a fandom made from the outside lists the work of a member who left", () => {
        // given
        showing([fandom(), fandom({ id: "orphan", name: "Gunvolt", status: "unreviewed" })]);

        // when
        renderPage();

        // then
        expect(screen.getByText(/Games\. Added on .*\. 4 stories\./)).toBeInTheDocument();
        expect(screen.getAllByText(/a member who left/)).toHaveLength(1);
    });

    it("offers Approve and Reject only for a fandom still waiting", () => {
        // given
        showing([fandom(), fandom({ id: "waiting", name: "Gunvolt", status: "unreviewed" })]);

        // when
        renderPage();

        // then
        expect(screen.getByText("filed")).toBeInTheDocument();
        expect(screen.getByText("to review")).toBeInTheDocument();
        expect(screen.getAllByRole("button", { name: "Approve" })).toHaveLength(1);
        expect(screen.getAllByRole("button", { name: "Reject…" })).toHaveLength(1);
    });

    it("searches any fandom by name, and characters by their fandom too", async () => {
        // given
        const user = userEvent.setup();
        renderPage();

        // then
        expect(
            screen.getByRole("searchbox", { name: "Search the waiting fandoms, or any fandom by name" }),
        ).toBeInTheDocument();

        // when
        await user.click(screen.getByRole("button", { name: "Characters" }));

        // then
        expect(
            screen.getByRole("searchbox", { name: "Search the waiting characters by their name or their fandom's" }),
        ).toBeInTheDocument();
    });
});
