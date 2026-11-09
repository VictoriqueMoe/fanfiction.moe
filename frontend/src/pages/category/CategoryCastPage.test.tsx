import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { CategoryCastPage } from "./CategoryCastPage";

const queries = vi.hoisted(() => ({ useCategory: vi.fn(), useCharacters: vi.fn(), useBrowse: vi.fn() }));

vi.mock("../../hooks/queries/works", () => queries);

function makeCharacter(id: string, name: string, aliases: string[] = []) {
    return { id, name, aliases, category_id: "gosick", is_original: false, status: "reviewed", is_open: true };
}

beforeEach(() => {
    queries.useCategory.mockReturnValue({
        category: { id: "gosick", name: "GOSICK", kind: "media", media_type: "anime", aliases: [], status: "reviewed" },
        loading: false,
        error: null,
    });
    queries.useCharacters.mockReturnValue({
        characters: [
            makeCharacter("v", "Victorique de Blois", ["ヴィクトリカ"]),
            makeCharacter("k", "Kazuya Kujou"),
            makeCharacter("a", "Avril Bradley"),
        ],
    });
    queries.useBrowse.mockReturnValue({ browse: null });
});

describe("CategoryCastPage", () => {
    it("links every character in the fandom to their page", () => {
        // when
        renderWithProviders(<CategoryCastPage />, {
            route: "/categories/gosick/characters",
            path: "/categories/:categoryId/characters",
        });

        // then
        expect(screen.getByRole("heading", { level: 1, name: "The cast of GOSICK" })).toBeInTheDocument();
        expect(within(screen.getByRole("list", { name: "Characters" })).getAllByRole("listitem")).toHaveLength(3);
        expect(screen.getByRole("link", { name: "Kazuya Kujou" })).toHaveAttribute("href", "/characters/k");
    });

    it("narrows the cast by any of a character's names", async () => {
        // given
        renderWithProviders(<CategoryCastPage />, {
            route: "/categories/gosick/characters",
            path: "/categories/:categoryId/characters",
        });

        // when
        await userEvent.type(screen.getByLabelText("Find a character"), "ヴィクトリカ");

        // then
        expect(within(screen.getByRole("list", { name: "Characters" })).getAllByRole("listitem")).toHaveLength(1);
        expect(screen.getByRole("link", { name: "Victorique de Blois" })).toBeInTheDocument();
    });
});
