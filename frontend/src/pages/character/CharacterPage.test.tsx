import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import type { CharacterPairing, CharacterProfile } from "../../types/api";
import { CharacterPage } from "./CharacterPage";

const universes = vi.hoisted(() => ({ useCharacterProfile: vi.fn() }));
const works = vi.hoisted(() => ({ useCategory: vi.fn(), useWorkList: vi.fn(), useCharacters: vi.fn() }));
const shelf = vi.hoisted(() => ({
    SHELF_PAGE_SIZE: 20,
    useSubscriptionState: vi.fn(),
    useCharacterPairings: vi.fn(),
}));
const mutations = vi.hoisted(() => ({
    follow: vi.fn(),
    unfollow: vi.fn(),
    makeCanon: vi.fn(),
}));

vi.mock("../../hooks/queries/universes", () => universes);
vi.mock("../../hooks/queries/works", () => works);
vi.mock("../../hooks/queries/shelf", () => shelf);
vi.mock("../../hooks/mutations/shelf", () => ({
    useSubscribe: () => ({ mutate: vi.fn(), isPending: false, error: null }),
    useUnsubscribe: () => ({ mutate: mutations.unfollow, isPending: false, error: null }),
    useFollowPairing: () => ({ mutate: mutations.follow, isPending: false, error: null }),
}));
vi.mock("../../hooks/mutations/universes", () => ({
    useMakeCharacterCanon: () => ({ mutate: mutations.makeCanon, reset: vi.fn(), isPending: false, error: null }),
}));
vi.mock("../../components/CommentsSection/CommentsSection", () => ({ CommentsSection: () => null }));

function pairing(overrides: Partial<CharacterPairing>): CharacterPairing {
    return {
        partner_id: "victorique",
        partner_name: "Victorique de Blois",
        kind: "romantic",
        story_count: 1,
        hidden_count: 0,
        following: false,
        ...overrides,
    };
}

function profile(overrides: Partial<CharacterProfile>): CharacterProfile {
    return {
        id: "kazuya",
        name: "Kazuya Kujou",
        is_original: false,
        fan_made: false,
        category_id: "gosick",
        aliases: [],
        status: "reviewed",
        is_open: true,
        backstory: "",
        relationships: [],
        can_edit: false,
        can_delete: false,
        can_make_canon: false,
        details_loading: false,
        ...overrides,
    };
}

beforeEach(() => {
    works.useCategory.mockReturnValue({ category: null });
    works.useWorkList.mockReturnValue({ list: null });
    works.useCharacters.mockReturnValue({ characters: [] });
    shelf.useSubscriptionState.mockReturnValue({ subscribed: false });
    shelf.useCharacterPairings.mockReturnValue({ list: null, error: null });
    mutations.follow.mockReset();
    mutations.unfollow.mockReset();
    mutations.makeCanon.mockReset();
});

describe("CharacterPage", () => {
    it("says the picture and description are on their way while they are looked up", () => {
        // given
        universes.useCharacterProfile.mockReturnValue({
            character: profile({ details_loading: true }),
            loading: false,
            error: null,
        });

        // when
        renderWithProviders(<CharacterPage />, {
            user: makeSessionUser(),
            route: "/characters/kazuya",
            path: "/characters/:characterId",
        });

        // then
        expect(screen.getByRole("status")).toHaveTextContent("Looking up Kazuya Kujou's picture and description…");
        expect(screen.queryByText("No profile yet.")).not.toBeInTheDocument();
    });

    it("tells a visitor who is not signed in to come back for them", () => {
        // given
        universes.useCharacterProfile.mockReturnValue({
            character: profile({ details_loading: true }),
            loading: false,
            error: null,
        });

        // when
        renderWithProviders(<CharacterPage />, { route: "/characters/kazuya", path: "/characters/:characterId" });

        // then
        expect(screen.getByRole("status")).toHaveTextContent("will be here the next time you open this page");
    });

    it("says there is no profile once nothing is being looked up", () => {
        // given
        universes.useCharacterProfile.mockReturnValue({ character: profile({}), loading: false, error: null });

        // when
        renderWithProviders(<CharacterPage />, { route: "/characters/kazuya", path: "/characters/:characterId" });

        // then
        expect(screen.getByText("No profile yet.")).toBeInTheDocument();
        expect(screen.queryByRole("status")).not.toBeInTheDocument();
    });

    it("credits a picture from Wikimedia Commons with a link to where it came from", () => {
        // given
        universes.useCharacterProfile.mockReturnValue({
            character: profile({
                id: "harry",
                name: "Harry Potter",
                image_url: "https://upload.wikimedia.org/thumb/radcliffe.jpg",
                image_credit: "Joella Marano, CC BY-SA 2.0",
                image_source_url: "https://commons.wikimedia.org/wiki/File:Daniel_Radcliffe_as_Harry_Potter.jpg",
            }),
            loading: false,
            error: null,
        });

        // when
        renderWithProviders(<CharacterPage />, { route: "/characters/harry", path: "/characters/:characterId" });

        // then
        expect(screen.getByText(/^Picture:/)).toHaveTextContent(
            "Picture: Joella Marano, CC BY-SA 2.0, via Wikimedia Commons",
        );
        expect(screen.getByRole("link", { name: "Joella Marano, CC BY-SA 2.0" })).toHaveAttribute(
            "href",
            "https://commons.wikimedia.org/wiki/File:Daniel_Radcliffe_as_Harry_Potter.jpg",
        );
    });

    it("calls a fan-made character fan-made instead of from the source", () => {
        // given
        universes.useCharacterProfile.mockReturnValue({
            character: profile({ id: "dracia", name: "Dracia Malfoy", fan_made: true }),
            loading: false,
            error: null,
        });

        // when
        renderWithProviders(<CharacterPage />, { route: "/characters/dracia", path: "/characters/:characterId" });

        // then
        expect(screen.getByText(/A fan-made character, shared by everyone who writes them\./)).toBeInTheDocument();
        expect(screen.queryByText(/A character from the source/)).not.toBeInTheDocument();
    });

    it("lists who the character is paired with in stories and which pairings you follow", () => {
        // given
        universes.useCharacterProfile.mockReturnValue({ character: profile({}), loading: false, error: null });
        shelf.useCharacterPairings.mockReturnValue({
            list: {
                pairings: [
                    pairing({ story_count: 3, pairing_id: "p1", following: true }),
                    pairing({ partner_id: "avril", partner_name: "Avril Bradley" }),
                ],
                total: 2,
                limit: 20,
                offset: 0,
            },
            error: null,
        });

        // when
        renderWithProviders(<CharacterPage />, {
            user: makeSessionUser(),
            route: "/characters/kazuya",
            path: "/characters/:characterId",
        });

        // then
        const rows = within(screen.getByRole("region", { name: "Relationships in stories" })).getAllByRole("listitem");
        expect(rows).toHaveLength(2);
        expect(rows[0]).toHaveTextContent("Kazuya Kujou × Victorique de Blois3 stories");
        expect(screen.getByRole("button", { name: "Following Kazuya Kujou × Victorique de Blois" })).toHaveAttribute(
            "aria-pressed",
            "true",
        );
        expect(screen.getByRole("button", { name: "Follow Kazuya Kujou × Avril Bradley" })).toHaveAttribute(
            "aria-pressed",
            "false",
        );
    });

    it("follows a pairing by its two characters and its type, and unfollows it by the pairing", async () => {
        // given a romance with Victorique you follow, and a friendship with her and with Avril you do not
        universes.useCharacterProfile.mockReturnValue({ character: profile({}), loading: false, error: null });
        shelf.useCharacterPairings.mockReturnValue({
            list: {
                pairings: [
                    pairing({ pairing_id: "p1", following: true }),
                    pairing({ kind: "platonic" }),
                    pairing({ partner_id: "avril", partner_name: "Avril Bradley", kind: "platonic" }),
                ],
                total: 3,
                limit: 20,
                offset: 0,
            },
            error: null,
        });
        renderWithProviders(<CharacterPage />, {
            user: makeSessionUser(),
            route: "/characters/kazuya",
            path: "/characters/:characterId",
        });

        // when
        await userEvent.click(screen.getByRole("button", { name: "Follow Kazuya Kujou & Avril Bradley" }));
        await userEvent.click(screen.getByRole("button", { name: "Following Kazuya Kujou × Victorique de Blois" }));

        // then
        expect(screen.getByRole("button", { name: "Follow Kazuya Kujou & Victorique de Blois" })).toHaveAttribute(
            "aria-pressed",
            "false",
        );
        expect(mutations.follow).toHaveBeenCalledWith({ characterIds: ["kazuya", "avril"], kind: "platonic" });
        expect(mutations.unfollow).toHaveBeenCalledWith({ kind: "pairing", id: "p1" });
    });

    it("turns an OC into a canon character after saying what that changes", async () => {
        // given
        const user = userEvent.setup();
        works.useCategory.mockReturnValue({ category: { id: "alien-stage", name: "Alien Stage", kind: "media" } });
        universes.useCharacterProfile.mockReturnValue({
            character: profile({
                id: "hyuna",
                name: "Hyuna",
                category_id: "alien-stage",
                is_original: true,
                can_make_canon: true,
            }),
            loading: false,
            error: null,
        });
        renderWithProviders(<CharacterPage />, {
            user: makeSessionUser(),
            route: "/characters/hyuna",
            path: "/characters/:characterId",
        });

        // when
        await user.click(screen.getByRole("button", { name: "This is a canon character" }));

        // then
        const dialog = screen.getByRole("dialog", { name: "Make Hyuna a canon character?" });
        expect(dialog).toHaveTextContent("Hyuna joins the cast of Alien Stage for every writer");
        expect(dialog).toHaveTextContent("The backstory is removed.");

        // when
        await user.click(within(dialog).getByRole("button", { name: "Make them canon" }));

        // then
        expect(mutations.makeCanon).toHaveBeenCalledWith("hyuna");
    });

    it("moves the old address of a merged character to the character it was merged into", () => {
        // given the address names an OC that was merged into the listed Luka
        universes.useCharacterProfile.mockImplementation(() => ({
            character: profile({ id: "listed-luka", name: "Luka" }),
            loading: false,
            error: null,
        }));

        // when
        renderWithProviders(<CharacterPage />, {
            user: makeSessionUser(),
            route: "/characters/own-luka",
            path: "/characters/:characterId",
        });

        // then the page loads by the listed Luka's address, so live updates about her reach it
        expect(universes.useCharacterProfile).toHaveBeenLastCalledWith("listed-luka");
        expect(screen.getByRole("heading", { name: "Luka" })).toBeInTheDocument();
    });

    it("offers no canon button on a character that cannot become one", () => {
        // given
        universes.useCharacterProfile.mockReturnValue({
            character: profile({ is_original: true, can_edit: true }),
            loading: false,
            error: null,
        });

        // when
        renderWithProviders(<CharacterPage />, {
            user: makeSessionUser(),
            route: "/characters/kazuya",
            path: "/characters/:characterId",
        });

        // then
        expect(screen.queryByRole("button", { name: "This is a canon character" })).not.toBeInTheDocument();
    });

    it("shows no pairings to a visitor who is not signed in", () => {
        // given
        universes.useCharacterProfile.mockReturnValue({ character: profile({}), loading: false, error: null });
        shelf.useCharacterPairings.mockReturnValue({
            list: { pairings: [pairing({})], total: 1, limit: 20, offset: 0 },
            error: null,
        });

        // when
        renderWithProviders(<CharacterPage />, { route: "/characters/kazuya", path: "/characters/:characterId" });

        // then
        expect(screen.queryByRole("region", { name: "Relationships in stories" })).not.toBeInTheDocument();
    });
});
