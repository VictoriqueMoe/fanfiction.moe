import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import type { WranglingCategory, WranglingCharacter } from "../../types/api";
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

function character(overrides: Partial<WranglingCharacter> = {}): WranglingCharacter {
    return {
        id: "dracia",
        name: "Dracia Malfoy",
        category_id: "harry-potter",
        category_name: "Harry Potter",
        created_by: "DamaAidara",
        created_at: "2026-11-10T19:34:02Z",
        story_count: 1,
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

function showingCharacters(characters: WranglingCharacter[]) {
    queries.useWranglingCharacters.mockReturnValue({
        list: { characters, total: characters.length, limit: 20, offset: 0 },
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
            "approveFanMade",
            "makeOriginal",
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

    it("shows a waiting character with only Approve, Fix and Reject", async () => {
        // given
        const user = userEvent.setup();
        showingCharacters([character({ similar: [{ id: "draco", name: "Draco Malfoy" }] })]);
        renderPage();

        // when
        await user.click(screen.getByRole("button", { name: "Characters" }));

        // then
        const slip = screen.getByRole("listitem");
        expect(
            within(slip)
                .getAllByRole("button")
                .map(button => button.textContent),
        ).toEqual(["Approve as…", "Fix…", "Reject…"]);
        expect(within(slip).getByRole("link", { name: "Draco Malfoy" })).toHaveAttribute("href", "/characters/draco");
    });

    it("approves a character only once its kind is chosen", async () => {
        // given
        const user = userEvent.setup();
        showingCharacters([character()]);
        renderPage();
        await user.click(screen.getByRole("button", { name: "Characters" }));

        // when
        await user.click(screen.getByRole("button", { name: "Approve as…" }));

        // then
        const approve = screen.getByRole("button", { name: "Approve" });
        expect(approve).toBeDisabled();

        // when
        await user.click(screen.getByRole("radio", { name: /^Fan-made/ }));
        await user.click(approve);

        // then
        expect(actions.approveFanMade.mutate).toHaveBeenCalledWith("dracia");
        expect(actions.approveCharacter.mutate).not.toHaveBeenCalled();
        expect(actions.makeOriginal.mutate).not.toHaveBeenCalled();
    });

    it("hands a character to the writer who added it", async () => {
        // given
        const user = userEvent.setup();
        showingCharacters([character()]);
        renderPage();
        await user.click(screen.getByRole("button", { name: "Characters" }));
        await user.click(screen.getByRole("button", { name: "Approve as…" }));

        // when
        await user.click(screen.getByRole("radio", { name: /^DamaAidara's own character/ }));
        await user.click(screen.getByRole("button", { name: "Approve" }));

        // then
        expect(actions.makeOriginal.mutate).toHaveBeenCalledWith("dracia");
    });

    it("cannot hand a character to a writer who left", async () => {
        // given
        const user = userEvent.setup();
        showingCharacters([character({ created_by: "" })]);
        renderPage();
        await user.click(screen.getByRole("button", { name: "Characters" }));

        // when
        await user.click(screen.getByRole("button", { name: "Approve as…" }));

        // then
        expect(screen.getAllByRole("radio")).toHaveLength(2);
        expect(screen.queryByRole("radio", { name: /own character/ })).not.toBeInTheDocument();
    });

    it("picks a close name to merge into from the Fix panel", async () => {
        // given
        const user = userEvent.setup();
        works.useCharacters.mockReturnValue({
            characters: [{ id: "draco", name: "Draco Malfoy", is_original: false, fan_made: false }],
        });
        showingCharacters([character({ similar: [{ id: "draco", name: "Draco Malfoy" }] })]);
        renderPage();
        await user.click(screen.getByRole("button", { name: "Characters" }));
        await user.click(screen.getByRole("button", { name: "Fix…" }));
        await user.click(screen.getByRole("button", { name: "Merge into another character" }));

        // when
        await user.click(
            within(screen.getByRole("group", { name: "Close to" })).getByRole("button", { name: "Draco Malfoy" }),
        );
        await user.click(screen.getByRole("button", { name: "Merge" }));

        // then
        expect(actions.mergeCharacter.mutate).toHaveBeenCalledWith({ id: "dracia", targetId: "draco" });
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
