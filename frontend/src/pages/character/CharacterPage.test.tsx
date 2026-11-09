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
}));

vi.mock("../../hooks/queries/universes", () => universes);
vi.mock("../../hooks/queries/works", () => works);
vi.mock("../../hooks/queries/shelf", () => shelf);
vi.mock("../../hooks/mutations/shelf", () => ({
    useSubscribe: () => ({ mutate: vi.fn(), isPending: false, error: null }),
    useUnsubscribe: () => ({ mutate: mutations.unfollow, isPending: false, error: null }),
    useFollowPairing: () => ({ mutate: mutations.follow, isPending: false, error: null }),
}));
vi.mock("../../components/CommentsSection/CommentsSection", () => ({ CommentsSection: () => null }));

function pairing(overrides: Partial<CharacterPairing>): CharacterPairing {
    return {
        partner_id: "victorique",
        partner_name: "Victorique de Blois",
        story_count: 1,
        following: false,
        ...overrides,
    };
}

function profile(overrides: Partial<CharacterProfile>): CharacterProfile {
    return {
        id: "kazuya",
        name: "Kazuya Kujou",
        is_original: false,
        category_id: "gosick",
        aliases: [],
        status: "reviewed",
        is_open: true,
        backstory: "",
        relationships: [],
        can_edit: false,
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
        const rows = within(screen.getByRole("region", { name: "Pairings" })).getAllByRole("listitem");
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

    it("follows a pairing by its two characters and unfollows it by the pairing", async () => {
        // given
        universes.useCharacterProfile.mockReturnValue({ character: profile({}), loading: false, error: null });
        shelf.useCharacterPairings.mockReturnValue({
            list: {
                pairings: [
                    pairing({ pairing_id: "p1", following: true }),
                    pairing({ partner_id: "avril", partner_name: "Avril Bradley" }),
                ],
                total: 2,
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
        await userEvent.click(screen.getByRole("button", { name: "Follow Kazuya Kujou × Avril Bradley" }));
        await userEvent.click(screen.getByRole("button", { name: "Following Kazuya Kujou × Victorique de Blois" }));

        // then
        expect(mutations.follow).toHaveBeenCalledWith(["kazuya", "avril"]);
        expect(mutations.unfollow).toHaveBeenCalledWith({ kind: "pairing", id: "p1" });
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
        expect(screen.queryByRole("region", { name: "Pairings" })).not.toBeInTheDocument();
    });
});
