import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import type { Subscription, SubscriptionList } from "../../types/api";
import { ShelfFollowingPage } from "./ShelfFollowingPage";

const queries = vi.hoisted(() => ({
    useSubscriptions: vi.fn(),
}));
const unfollow = vi.hoisted(() => vi.fn());

vi.mock("../../hooks/queries/shelf", () => queries);
vi.mock("../../hooks/mutations/shelf", () => ({
    useUnsubscribe: () => ({ mutate: unfollow, isPending: false, error: null }),
}));

function writer(id: number): Subscription {
    return {
        kind: "user",
        id: `writer-${id}`,
        title: `writer${id}`,
        username: `writer${id}`,
        created_at: "2026-11-08T10:00:00Z",
    };
}

function listOf(subscriptions: Subscription[], total: number): SubscriptionList {
    return { subscriptions, counts: { user: 300, character: 12 }, total, hidden_count: 0, limit: 20, offset: 0 };
}

beforeEach(() => {
    unfollow.mockReset();
    queries.useSubscriptions.mockReturnValue({ list: listOf([], 0), loading: false, error: null });
});

describe("ShelfFollowingPage", () => {
    it("counts every kind of follow and opens on stories", () => {
        // when
        renderWithProviders(<ShelfFollowingPage />, { user: makeSessionUser(), route: "/shelf/following" });

        // then
        expect(queries.useSubscriptions).toHaveBeenCalledWith("fanfic", { offset: 0, limit: 20, search: "" });
        expect(screen.getByRole("button", { name: "Stories (0)", pressed: true })).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Writers (300)" })).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Characters (12)" })).toBeInTheDocument();
        expect(screen.getByText("You follow no stories yet.")).toBeInTheDocument();
    });

    it("links a followed fandom to its page and says what you are told", () => {
        // given
        queries.useSubscriptions.mockReturnValue({
            list: listOf([{ kind: "fandom", id: "f1", title: "GOSICK", created_at: "2026-11-08T10:00:00Z" }], 1),
            loading: false,
            error: null,
        });

        // when
        renderWithProviders(<ShelfFollowingPage />, {
            user: makeSessionUser(),
            route: "/shelf/following?kind=fandom",
        });

        // then
        expect(queries.useSubscriptions).toHaveBeenCalledWith("fandom", { offset: 0, limit: 20, search: "" });
        expect(screen.getByRole("link", { name: "GOSICK" })).toHaveAttribute("href", "/categories/f1");
        expect(
            screen.getByText("You are told here, not by email, when a fandom you follow gets a new story."),
        ).toBeInTheDocument();
    });

    it("lists one page of writers and pages through the rest", () => {
        // given
        queries.useSubscriptions.mockReturnValue({
            list: listOf(
                Array.from({ length: 20 }, (_, index) => writer(index + 21)),
                300,
            ),
            loading: false,
            error: null,
        });

        // when
        renderWithProviders(<ShelfFollowingPage />, {
            user: makeSessionUser(),
            route: "/shelf/following?kind=user&page=2",
        });

        // then
        expect(queries.useSubscriptions).toHaveBeenCalledWith("user", { offset: 20, limit: 20, search: "" });
        const rows = within(screen.getByRole("list", { name: "Writers" })).getAllByRole("listitem");
        expect(rows).toHaveLength(20);
        expect(within(rows[0]).getByRole("link", { name: "writer21" })).toHaveAttribute("href", "/users/writer21");
        expect(screen.getAllByRole("navigation", { name: "Pages of Writers" })[0]).toBeInTheDocument();
    });

    it("searches within the kind being shown", () => {
        // when
        renderWithProviders(<ShelfFollowingPage />, {
            user: makeSessionUser(),
            route: "/shelf/following?kind=user&search=marg",
        });

        // then
        expect(queries.useSubscriptions).toHaveBeenCalledWith("user", { offset: 0, limit: 20, search: "marg" });
        expect(screen.getByLabelText("Search your writers")).toHaveValue("marg");
    });

    it("keeps how many you chose to see when you switch kind", async () => {
        // given
        renderWithProviders(<ShelfFollowingPage />, {
            user: makeSessionUser(),
            route: "/shelf/following?per=50&page=3",
        });

        // when
        await userEvent.click(screen.getByRole("button", { name: "Writers (300)" }));

        // then
        expect(queries.useSubscriptions).toHaveBeenLastCalledWith("user", { offset: 0, limit: 50, search: "" });
    });

    it("unfollows the writer on that row", async () => {
        // given
        queries.useSubscriptions.mockReturnValue({ list: listOf([writer(1)], 1), loading: false, error: null });
        renderWithProviders(<ShelfFollowingPage />, { user: makeSessionUser(), route: "/shelf/following?kind=user" });

        // when
        await userEvent.click(screen.getByRole("button", { name: "Unfollow writer1" }));

        // then
        expect(unfollow).toHaveBeenCalledWith({ kind: "user", id: "writer-1" });
    });
});
