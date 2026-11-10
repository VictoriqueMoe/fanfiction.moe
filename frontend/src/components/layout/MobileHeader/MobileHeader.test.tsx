import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../../test-utils/fixtures/contexts";
import { renderWithProviders } from "../../../test-utils/render";
import { MobileHeader } from "./MobileHeader";

vi.mock("../../../hooks/queries/notifications", () => ({
    useUnreadCount: (signedIn: boolean) => ({ count: signedIn ? 2 : 0 }),
}));
vi.mock("../../../hooks/queries/chat", () => ({ useChatUnread: (signedIn: boolean) => ({ count: signedIn ? 1 : 0 }) }));
vi.mock("../../../hooks/queries/search", () => ({ useQuickSearch: () => ({ results: [] }) }));
vi.mock("../../../hooks/mutations/auth", () => ({ useLogout: () => ({ mutate: vi.fn(), isPending: false }) }));

describe("MobileHeader", () => {
    it("keeps the bar to a menu button, the site name and logging in", () => {
        // when
        renderWithProviders(<MobileHeader />);

        // then
        const bar = screen.getByRole("banner");
        expect(within(bar).getByRole("button", { name: "Menu" })).toBeInTheDocument();
        expect(within(bar).getByRole("link", { name: "Log in" })).toHaveAttribute("href", "/login");
        expect(within(bar).queryByRole("navigation")).not.toBeInTheDocument();
    });

    it("opens the site links, search and signing in from the menu", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<MobileHeader />);

        // when
        await user.click(screen.getByRole("button", { name: "Menu" }));

        // then
        const menu = screen.getByRole("dialog");
        expect(within(menu).getByRole("search")).toBeInTheDocument();
        expect(within(menu).getByRole("link", { name: "Card catalogue" })).toHaveAttribute("href", "/browse");
        expect(within(menu).getByRole("link", { name: "Suggestions" })).toHaveAttribute("href", "/suggestions");
        expect(within(menu).getByRole("link", { name: "Sign up" })).toHaveAttribute("href", "/register");
    });

    it("shows a member what is waiting and their own pages", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<MobileHeader />, { user: makeSessionUser({ username: "victorica" }) });

        // when
        await user.click(screen.getByRole("button", { name: "Menu, 3 new" }));

        // then
        const menu = screen.getByRole("dialog");
        expect(within(menu).getByRole("link", { name: "Your profile" })).toHaveAttribute("href", "/users/victorica");
        expect(within(menu).getByRole("link", { name: /Notes/ })).toHaveTextContent("2");
        expect(within(menu).getByRole("button", { name: "Log out" })).toBeInTheDocument();
        expect(screen.getByRole("link", { name: "Post a story" })).toHaveAttribute("href", "/stories/new");
    });
});
