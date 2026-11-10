import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../../test-utils/render";
import { AccountMenu } from "./AccountMenu";

vi.mock("../../../hooks/mutations/auth", () => ({
    useLogout: () => ({ mutate: vi.fn(), isPending: false }),
}));

function renderMenu(overrides: Partial<{ notes: number; letters: number; admin: boolean }> = {}) {
    return renderWithProviders(
        <AccountMenu name="Victorica" username="victorica" notes={0} letters={0} admin={false} {...overrides} />,
    );
}

describe("AccountMenu", () => {
    it("opens a menu of the member's own pages from their name", async () => {
        // given
        const user = userEvent.setup();
        renderMenu();

        // when
        await user.click(screen.getByRole("button", { name: "Victorica, your menu" }));

        // then
        const menu = screen.getByRole("list");
        expect(within(menu).getByRole("link", { name: "Your profile" })).toHaveAttribute("href", "/users/victorica");
        expect(within(menu).getByRole("link", { name: "Notes" })).toHaveAttribute("href", "/notifications");
        expect(within(menu).getByRole("link", { name: "Letters" })).toHaveAttribute("href", "/messages");
        expect(within(menu).getByRole("link", { name: "Shelf" })).toHaveAttribute("href", "/shelf");
        expect(within(menu).getByRole("button", { name: "Log out" })).toBeInTheDocument();
        expect(within(menu).queryByRole("link", { name: "Admin" })).not.toBeInTheDocument();
    });

    it("adds the back office for staff", async () => {
        // given
        const user = userEvent.setup();
        renderMenu({ admin: true });

        // when
        await user.click(screen.getByRole("button", { name: /Victorica/ }));

        // then
        expect(screen.getByRole("link", { name: "Admin" })).toHaveAttribute("href", "/admin");
    });

    it("counts unread notes and letters on the name and on each page", async () => {
        // given
        const user = userEvent.setup();
        renderMenu({ notes: 3, letters: 2 });

        // when
        await user.click(screen.getByRole("button", { name: "Victorica, your menu, 5 new" }));

        // then
        expect(screen.getByRole("link", { name: "Notes, 3 new" })).toBeInTheDocument();
        expect(screen.getByRole("link", { name: "Letters, 2 new" })).toBeInTheDocument();
    });

    it("closes on Escape and hands focus back to the name", async () => {
        // given
        const user = userEvent.setup();
        renderMenu();
        const trigger = screen.getByRole("button", { name: /Victorica/ });
        await user.click(trigger);

        // when
        await user.keyboard("{Escape}");

        // then
        expect(screen.queryByRole("list")).not.toBeInTheDocument();
        expect(trigger).toHaveAttribute("aria-expanded", "false");
        expect(trigger).toHaveFocus();
    });

    it("closes when the member clicks somewhere else", async () => {
        // given
        const user = userEvent.setup();
        renderMenu();
        await user.click(screen.getByRole("button", { name: /Victorica/ }));

        // when
        await user.click(document.body);

        // then
        expect(screen.queryByRole("list")).not.toBeInTheDocument();
    });
});
