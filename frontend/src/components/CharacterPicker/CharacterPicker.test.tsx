import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { PickedCategory } from "../../domain/posting";
import { renderWithProviders } from "../../test-utils/render";
import type { Character } from "../../types/api";
import { CharacterPicker } from "./CharacterPicker";

const queries = vi.hoisted(() => ({
    useCharacters: vi.fn(),
    useCategories: vi.fn(),
    useMyCharactersWithoutFandom: vi.fn(),
}));

vi.mock("../../hooks/queries/works", () => queries);
vi.mock("../../hooks/queries/search", () => ({ useSiteSearch: () => ({ results: [] }), SEARCH_DEBOUNCE_MS: 0 }));

const GOSICK: PickedCategory = {
    id: "gosick",
    name: "Gosick",
    kind: "media",
    mediaType: "anime",
    owner: null,
    isNew: false,
};

async function typeNewCharacter(name: string, onChange = vi.fn()) {
    const user = userEvent.setup();
    renderWithProviders(<CharacterPicker categories={[GOSICK]} noFandom={false} value={[]} onChange={onChange} />);

    await user.type(screen.getByRole("combobox"), name);
    await user.click(screen.getByRole("option", { name: new RegExp(`Add “${name}” as a new character`) }));

    return { user, onChange };
}

beforeEach(() => {
    queries.useCharacters.mockReturnValue({ characters: [] });
    queries.useCategories.mockReturnValue({ categories: [] });
    queries.useMyCharactersWithoutFandom.mockReturnValue({ characters: [] });
});

describe("CharacterPicker", () => {
    it("holds a typed character on the form until the story is posted", async () => {
        // given
        const { user, onChange } = await typeNewCharacter("Avril");

        // when
        await user.click(screen.getByRole("button", { name: "Add character" }));

        // then
        expect(onChange).toHaveBeenCalledWith([
            expect.objectContaining({ name: "Avril", categoryId: "gosick", isOriginal: false, isNew: true }),
        ]);
    });

    it("points to a character the fandom already lists instead of typing them again", async () => {
        // given
        queries.useCharacters.mockReturnValue({
            characters: [
                { id: "kazuya", name: "Kazuya", category_id: "gosick", is_original: false },
            ] as unknown as Character[],
        });

        // when
        await typeNewCharacter("kazuya");

        // then
        expect(screen.getByRole("alert")).toHaveTextContent(
            "kazuya is already listed. Pick them from the list instead.",
        );
        expect(screen.getByRole("button", { name: "Add character" })).toBeDisabled();
    });

    it("lists the writer's own OCs in a story with no fandom", async () => {
        // given
        const user = userEvent.setup();
        queries.useMyCharactersWithoutFandom.mockReturnValue({
            characters: [
                { id: "avril", name: "Avril", category_id: null, is_original: true, owner: { username: "victorique" } },
            ] as unknown as Character[],
        });
        const onChange = vi.fn();
        renderWithProviders(<CharacterPicker categories={[]} noFandom value={[]} onChange={onChange} />);

        // when
        await user.click(screen.getByRole("combobox"));
        await user.click(screen.getByRole("option", { name: /Avril/ }));

        // then
        expect(onChange).toHaveBeenCalledWith([
            expect.objectContaining({ id: "avril", categoryId: "", isOriginal: true, isNew: false }),
        ]);
    });

    it("makes a typed name the writer's own OC in a story with no fandom", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        renderWithProviders(<CharacterPicker categories={[]} noFandom value={[]} onChange={onChange} />);
        await user.type(screen.getByRole("combobox"), "Avril");
        await user.click(screen.getByRole("option", { name: /Add “Avril” as your own original character/ }));

        // when
        await user.click(screen.getByRole("button", { name: "Add character" }));

        // then
        expect(onChange).toHaveBeenCalledWith([
            expect.objectContaining({ name: "Avril", categoryId: "", isOriginal: true }),
        ]);
    });
});
