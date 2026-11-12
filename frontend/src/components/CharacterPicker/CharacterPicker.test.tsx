import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type { PickedCategory } from "../../domain/posting";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import type { Category, Character } from "../../types/api";
import { CharacterPicker } from "./CharacterPicker";

const queries = vi.hoisted(() => ({
    useCharacters: vi.fn(),
    useCategories: vi.fn(),
    useMyCharactersWithoutFandom: vi.fn(),
}));

const search = vi.hoisted(() => ({ useSiteSearch: vi.fn() }));

vi.mock("../../hooks/queries/works", () => queries);
vi.mock("../../hooks/queries/search", () => ({ useSiteSearch: search.useSiteSearch, SEARCH_DEBOUNCE_MS: 0 }));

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
    renderWithProviders(
        <CharacterPicker categories={[GOSICK]} noFandom={false} value={[]} pairings={[]} onChange={onChange} />,
    );

    await user.type(screen.getByRole("combobox"), name);
    await user.click(screen.getByRole("option", { name: new RegExp(`Add “${name}” as a new character`) }));

    return { user, onChange };
}

beforeEach(() => {
    queries.useCharacters.mockReturnValue({ characters: [] });
    queries.useCategories.mockReturnValue({ categories: [] });
    queries.useMyCharactersWithoutFandom.mockReturnValue({ characters: [] });
    search.useSiteSearch.mockReturnValue({ results: [] });
});

describe("CharacterPicker", () => {
    it("holds a typed character on the form until the story is posted", async () => {
        // given
        const { user, onChange } = await typeNewCharacter("Avril");

        // when
        await user.click(screen.getByRole("button", { name: "Add character" }));

        // then
        expect(onChange).toHaveBeenCalledWith(
            [expect.objectContaining({ name: "Avril", categoryId: "gosick", isOriginal: false, isNew: true })],
            [],
        );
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

    it("adds a canon character missing from a fandom's official list, for everyone and checked later", async () => {
        // given a fandom whose official list has arrived
        queries.useCategories.mockReturnValue({
            categories: [{ id: "gosick", name: "Gosick", external: "ready" }] as unknown as Category[],
        });
        const { user, onChange } = await typeNewCharacter("Avril");

        // when
        await user.click(screen.getByRole("button", { name: "Add character" }));

        // then
        expect(onChange).toHaveBeenCalledWith(
            [expect.objectContaining({ name: "Avril", categoryId: "gosick", isOriginal: false, isNew: true })],
            [],
        );
    });

    it("says a missing canon character joins the official list's cast", async () => {
        // given
        queries.useCategories.mockReturnValue({
            categories: [{ id: "gosick", name: "Gosick", external: "ready" }] as unknown as Category[],
        });

        // when
        await typeNewCharacter("Avril");

        // then
        expect(
            screen.getByText(/join the fandom's cast for every writer, marked new until they are checked/),
        ).toBeInTheDocument();
    });

    it("offers a close name already in the cast before adding a new one", async () => {
        // given a cast that has the character under their name in another order
        const riddle = { id: "riddle", name: "Riddle Rosehearts", category_id: "gosick", is_original: false };
        queries.useCharacters.mockReturnValue({ characters: [riddle] as unknown as Character[] });
        search.useSiteSearch.mockReturnValue({ results: [{ id: "riddle", title: "Riddle Rosehearts" }] });
        const { user, onChange } = await typeNewCharacter("Rosehearts Riddle");

        // when
        await user.click(screen.getByRole("button", { name: "Pick Riddle Rosehearts" }));

        // then
        expect(onChange).toHaveBeenCalledWith([expect.objectContaining({ id: "riddle", isNew: false })], []);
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
        renderWithProviders(<CharacterPicker categories={[]} noFandom value={[]} pairings={[]} onChange={onChange} />);

        // when
        await user.click(screen.getByRole("combobox"));
        await user.click(screen.getByRole("option", { name: /Avril/ }));

        // then
        expect(onChange).toHaveBeenCalledWith(
            [expect.objectContaining({ id: "avril", categoryId: "", isOriginal: true, isNew: false })],
            [],
        );
    });

    it("lists the writer's own OCs before the rest of the cast", async () => {
        // given
        const user = userEvent.setup();
        queries.useCharacters.mockReturnValue({
            characters: [
                { id: "kazuya", name: "Kazuya Kujou", category_id: "gosick", is_original: false },
                {
                    id: "lila",
                    name: "Lila",
                    category_id: "gosick",
                    is_original: true,
                    owner: { id: "someone", username: "someone" },
                },
                {
                    id: "avril-ii",
                    name: "Avril II",
                    category_id: "gosick",
                    is_original: true,
                    owner: { id: "user-1", username: "testuser" },
                },
            ] as unknown as Character[],
        });
        renderWithProviders(
            <CharacterPicker categories={[GOSICK]} noFandom={false} value={[]} pairings={[]} onChange={vi.fn()} />,
            {
                user: makeSessionUser({ id: "user-1" }),
            },
        );

        // when
        await user.click(screen.getByRole("combobox"));

        // then
        const names = screen.getAllByRole("option").map(option => option.textContent);
        expect(names[0]).toContain("Avril II");
        expect(names.slice(1).join(" ")).toContain("Kazuya Kujou");
    });

    it("says how to make a first OC in a story with no fandom", () => {
        // when
        renderWithProviders(<CharacterPicker categories={[]} noFandom value={[]} pairings={[]} onChange={vi.fn()} />);

        // then
        expect(
            screen.getByText(/You have no characters of your own without a fandom yet. Type a name to make one./),
        ).toBeInTheDocument();
    });

    it("makes a typed name the writer's own OC in a story with no fandom", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        renderWithProviders(<CharacterPicker categories={[]} noFandom value={[]} pairings={[]} onChange={onChange} />);
        await user.type(screen.getByRole("combobox"), "Avril");
        await user.click(screen.getByRole("option", { name: /Add “Avril” as your own original character/ }));

        // when
        await user.click(screen.getByRole("button", { name: "Add character" }));

        // then
        expect(onChange).toHaveBeenCalledWith(
            [expect.objectContaining({ name: "Avril", categoryId: "", isOriginal: true })],
            [],
        );
    });
});
