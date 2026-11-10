import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import type { Suggestion } from "../../types/api";
import { SuggestionPage } from "./SuggestionPage";
import { SuggestionsPage } from "./SuggestionsPage";

const queries = vi.hoisted(() => ({ useSuggestions: vi.fn(), useSuggestion: vi.fn() }));
const mutations = vi.hoisted(() => ({
    create: { mutate: vi.fn(), isPending: false, error: null },
    change: { mutate: vi.fn(), isPending: false, error: null },
}));

vi.mock("../../hooks/queries/suggestions", () => queries);
vi.mock("../../hooks/mutations/suggestions", () => ({
    useCreateSuggestion: () => mutations.create,
    useSetSuggestionStatus: () => mutations.change,
}));

const open: Suggestion = {
    id: "sg-1",
    author: { id: "u-1", username: "kazuya", display_name: "Kazuya" },
    body: "A dark theme for the reader, please.",
    status: "open",
    created_at: "2026-11-10T09:00:00Z",
};

beforeEach(() => {
    queries.useSuggestions.mockReturnValue({
        suggestions: { suggestions: [open], total: 1, limit: 20, offset: 0 },
        loading: false,
        error: null,
    });
    queries.useSuggestion.mockReturnValue({ suggestion: open, loading: false, error: null });
});

describe("SuggestionsPage", () => {
    it("lists open suggestions first, each linking to its own page", () => {
        // when
        renderWithProviders(<SuggestionsPage />);

        // then
        expect(queries.useSuggestions).toHaveBeenCalledWith("open", expect.anything());
        expect(screen.getByText("A dark theme for the reader, please.")).toBeInTheDocument();
        expect(screen.getByRole("link", { name: /Sent by Kazuya/ })).toHaveAttribute("href", "/suggestions/sg-1");
    });

    it("sends what a member writes, trimmed", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<SuggestionsPage />, { user: makeSessionUser() });

        // when
        await user.type(screen.getByLabelText("Your suggestion"), "  Bigger fonts  ");
        await user.click(screen.getByRole("button", { name: "Send suggestion" }));

        // then
        expect(mutations.create.mutate).toHaveBeenCalledWith({ body: "Bigger fonts" }, expect.anything());
    });

    it("asks a visitor to log in instead of offering the form", () => {
        // when
        renderWithProviders(<SuggestionsPage />);

        // then
        expect(screen.queryByLabelText("Your suggestion")).not.toBeInTheDocument();
        expect(screen.getByRole("link", { name: "Log in" })).toHaveAttribute("href", "/login");
    });

    it("gives the admin Mark as done and Archive buttons", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<SuggestionsPage />, {
            user: makeSessionUser(),
            auth: { permissions: ["manage_settings"] },
        });

        // when
        await user.click(screen.getByRole("button", { name: "Mark as done" }));
        await user.click(screen.getByRole("button", { name: "Archive" }));

        // then
        expect(mutations.change.mutate).toHaveBeenCalledWith({ id: "sg-1", status: "done" });
        expect(mutations.change.mutate).toHaveBeenCalledWith({ id: "sg-1", status: "archived" });
    });

    it("gives everyone else no buttons to change a suggestion", () => {
        // when
        renderWithProviders(<SuggestionsPage />, { user: makeSessionUser() });

        // then
        expect(screen.queryByRole("button", { name: "Mark as done" })).not.toBeInTheDocument();
        expect(screen.queryByRole("button", { name: "Archive" })).not.toBeInTheDocument();
    });
});

describe("SuggestionPage", () => {
    it("shows the one suggestion a notification links to", () => {
        // when
        renderWithProviders(<SuggestionPage />, { route: "/suggestions/sg-1", path: "/suggestions/:id" });

        // then
        expect(queries.useSuggestion).toHaveBeenCalledWith("sg-1");
        expect(screen.getByText("A dark theme for the reader, please.")).toBeInTheDocument();
        expect(screen.getByText(/Sent by Kazuya/)).toBeInTheDocument();
    });
});
