import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import { FollowButton } from "./FollowButton";

const queries = vi.hoisted(() => ({ useSubscriptionState: vi.fn() }));
const mutations = vi.hoisted(() => ({ useSubscribe: vi.fn(), useUnsubscribe: vi.fn() }));

vi.mock("../../hooks/queries/shelf", () => queries);
vi.mock("../../hooks/mutations/shelf", () => mutations);

const subscribe = vi.fn();
const unsubscribe = vi.fn();

beforeEach(() => {
    queries.useSubscriptionState.mockReturnValue({ subscribed: false });
    mutations.useSubscribe.mockReturnValue({ mutate: subscribe, isPending: false, error: null });
    mutations.useUnsubscribe.mockReturnValue({ mutate: unsubscribe, isPending: false, error: null });
});

describe("FollowButton", () => {
    it("follows the universe for a signed-in reader", async () => {
        // given
        renderWithProviders(<FollowButton target={{ kind: "universe", id: "u-1" }} what="universe" />, {
            user: makeSessionUser(),
        });

        // when
        await userEvent.click(screen.getByRole("button", { name: "Follow this universe" }));

        // then
        expect(subscribe).toHaveBeenCalledWith({ kind: "universe", id: "u-1" });
    });

    it("unfollows a character already followed", async () => {
        // given
        queries.useSubscriptionState.mockReturnValue({ subscribed: true });
        renderWithProviders(<FollowButton target={{ kind: "character", id: "c-1" }} what="character" />, {
            user: makeSessionUser(),
        });

        // when
        await userEvent.click(screen.getByRole("button", { name: "Following this character", pressed: true }));

        // then
        expect(unsubscribe).toHaveBeenCalledWith({ kind: "character", id: "c-1" });
    });

    it("shows nothing to a visitor who is not signed in", () => {
        // when
        renderWithProviders(<FollowButton target={{ kind: "universe", id: "u-1" }} what="universe" />);

        // then
        expect(screen.queryByRole("button")).not.toBeInTheDocument();
    });
});
