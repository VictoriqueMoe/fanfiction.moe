import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import type { CharacterProfile } from "../../types/api";
import { CharacterEditPage } from "./CharacterEditPage";

const universes = vi.hoisted(() => ({ useCharacterProfile: vi.fn() }));
const works = vi.hoisted(() => ({
    useCategory: vi.fn(),
    useCharacters: vi.fn(),
    useMyCharactersWithoutFandom: vi.fn(),
}));
const mutations = vi.hoisted(() => ({ update: vi.fn(), relate: vi.fn(), remove: vi.fn() }));

vi.mock("../../hooks/queries/universes", () => universes);
vi.mock("../../hooks/queries/works", () => works);
vi.mock("../../hooks/mutations/universes", () => ({
    useUpdateCharacterProfile: () => ({ mutate: mutations.update, isPending: false, error: null }),
    useSetCharacterRelationships: () => ({ mutate: mutations.relate, isPending: false, error: null }),
    useUploadCharacterImage: () => ({ mutate: vi.fn(), isPending: false, isSuccess: false, error: null }),
    useDeleteCharacter: () => ({ mutate: mutations.remove, reset: vi.fn(), isPending: false, error: null }),
}));
vi.mock("../../components/SimpleTextEditor/SimpleTextEditor", async () => ({
    SimpleTextEditor: (await import("../../test-utils/simpleTextEditor")).SimpleTextEditorStandIn,
}));
vi.mock("../../components/RichTextEditor/RichTextEditor", () => ({ RichTextEditor: () => null }));

function profile(overrides: Partial<CharacterProfile>): CharacterProfile {
    return {
        id: "mira",
        name: "Mira",
        is_original: true,
        fan_made: false,
        category_id: "saltmarsh",
        aliases: [],
        status: "reviewed",
        is_open: true,
        description: "",
        backstory: "",
        relationships: [],
        can_edit: true,
        can_delete: false,
        can_make_canon: false,
        details_loading: false,
        ...overrides,
    };
}

function renderEditor(character: CharacterProfile) {
    universes.useCharacterProfile.mockReturnValue({ character, loading: false, error: null });

    return renderWithProviders(<CharacterEditPage />, {
        user: makeSessionUser(),
        route: `/characters/${character.id}/edit`,
        path: "/characters/:characterId/edit",
    });
}

beforeEach(() => {
    works.useCategory.mockReturnValue({
        category: { id: "saltmarsh", name: "The Saltmarsh Archive", kind: "universe" },
    });
    works.useCharacters.mockReturnValue({ characters: [] });
    works.useMyCharactersWithoutFandom.mockReturnValue({ characters: [] });
    mutations.update.mockReset();
    mutations.relate.mockReset();
    mutations.remove.mockReset();
});

describe("CharacterEditPage", () => {
    it("saves a new name with the rest of the profile", async () => {
        // given an OC who only has a first name
        const user = userEvent.setup();
        renderEditor(profile({}));

        // when her surname is added
        await user.type(screen.getByRole("textbox", { name: "Name" }), " Vale");
        await user.click(screen.getByRole("button", { name: "Save the profile" }));

        // then
        expect(mutations.update).toHaveBeenCalledWith(
            { characterId: "mira", input: { name: "Mira Vale", description: "", backstory: "", is_open: true } },
            expect.anything(),
        );
    });

    it("will not save without a name", async () => {
        // given
        const user = userEvent.setup();
        renderEditor(profile({}));

        // when
        await user.clear(screen.getByRole("textbox", { name: "Name" }));

        // then
        expect(screen.getByRole("button", { name: "Save the profile" })).toBeDisabled();
    });

    it("deletes a character no story lists after saying what goes with them", async () => {
        // given
        const user = userEvent.setup();
        renderEditor(profile({ can_delete: true }));

        // when
        await user.click(screen.getByRole("button", { name: "Delete the character" }));

        // then
        const dialog = screen.getByRole("dialog", { name: "Delete Mira?" });
        expect(dialog).toHaveTextContent("This cannot be undone.");

        // when
        await user.click(within(dialog).getByRole("button", { name: "Delete them" }));

        // then
        expect(mutations.remove).toHaveBeenCalledWith("mira", expect.anything());
    });

    it("tells the creator why a character a story lists cannot be deleted", () => {
        // when
        renderEditor(
            profile({
                can_delete: false,
                owner: { id: makeSessionUser().id, username: "victorique", display_name: "Victorique" },
            }),
        );

        // then
        expect(screen.queryByRole("button", { name: "Delete the character" })).not.toBeInTheDocument();
        expect(
            screen.getByText("Mira can be deleted once no story lists them, your drafts included."),
        ).toBeInTheDocument();
    });

    it("shows staff who may only edit no delete section at all", () => {
        // when someone else's OC is opened by staff without the delete permission
        renderEditor(profile({ can_delete: false, owner: { id: "avril", username: "avril", display_name: "Avril" } }));

        // then
        expect(screen.queryByRole("heading", { name: "Delete" })).not.toBeInTheDocument();
    });
});
