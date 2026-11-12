import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import type { Category } from "../../types/api";
import { UniverseRemoval } from "./UniverseRemoval";

const removal = vi.hoisted(() => ({ mutate: vi.fn() }));

vi.mock("../../hooks/mutations/universes", () => ({
    useDeleteUniverse: () => ({ mutate: removal.mutate, reset: vi.fn(), isPending: false, error: null }),
}));

const universe: Category = {
    id: "u-1",
    name: "The Lantern Isles",
    kind: "universe",
    media_type: null,
    aliases: [],
    status: "reviewed",
    is_open: true,
    deleted: false,
    can_edit: true,
};

describe("UniverseRemoval", () => {
    it("warns what goes and what other writers keep before deleting", async () => {
        // given
        renderWithProviders(<UniverseRemoval universe={universe} ownerUsername="victorique" />);

        // when
        await userEvent.click(screen.getByRole("button", { name: "Delete universe" }));

        // then
        const dialog = screen.getByRole("dialog", { name: "Delete universe?" });
        expect(dialog).toHaveTextContent("your stories in it, its lore pages, the comments on it and your characters");
        expect(dialog).toHaveTextContent("Characters other writers used in their stories stay as names only");
        expect(removal.mutate).not.toHaveBeenCalled();
    });

    it("deletes the universe once confirmed", async () => {
        // given
        renderWithProviders(<UniverseRemoval universe={universe} ownerUsername="victorique" />);
        await userEvent.click(screen.getByRole("button", { name: "Delete universe" }));

        // when
        const dialog = screen.getByRole("dialog", { name: "Delete universe?" });
        await userEvent.click(within(dialog).getByRole("button", { name: "Delete universe" }));

        // then
        expect(removal.mutate).toHaveBeenCalledWith("u-1", expect.anything());
    });
});
