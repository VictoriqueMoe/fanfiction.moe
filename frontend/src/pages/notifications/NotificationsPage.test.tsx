import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import type { AppNotification } from "../../types/api";
import { NotificationsPage } from "./NotificationsPage";

const queries = vi.hoisted(() => ({
    NOTIFICATIONS_PAGE_SIZE: 20,
    useNotifications: vi.fn(),
    useUnreadCount: vi.fn(),
}));

vi.mock("../../hooks/queries/notifications", () => queries);

function makeNote(id: number, read: boolean): AppNotification {
    return {
        id,
        type: "fanfic_commented",
        reference_id: "story-a",
        reference_type: "fanfic",
        actor: { id: `reader-${id}`, username: `reader${id}`, display_name: "" },
        message: id === 1 ? "I loved the library scene" : undefined,
        read,
        created_at: "2026-11-02T10:00:00Z",
        count: 1,
    };
}

beforeEach(() => {
    queries.useNotifications.mockReturnValue({
        list: { notifications: [makeNote(1, false), makeNote(2, false)], total: 2, limit: 20, offset: 0 },
        loading: false,
        error: null,
    });
    queries.useUnreadCount.mockReturnValue({ count: 2, loading: false });
});

describe("NotificationsPage", () => {
    it("opens on the unread notes, each with its own mark as read", () => {
        // when
        renderWithProviders(<NotificationsPage />, { user: makeSessionUser(), route: "/notifications" });

        // then
        expect(queries.useNotifications).toHaveBeenCalledWith("unread", { offset: 0, limit: 20, search: "" }, true);
        expect(screen.getByRole("button", { name: "Unread (2)", pressed: true })).toBeInTheDocument();
        const notes = screen.getAllByRole("listitem");
        expect(notes).toHaveLength(2);
        expect(within(notes[0]).getByRole("button", { name: "Mark as read" })).toBeInTheDocument();
        expect(within(notes[0]).getByText("I loved the library scene")).toBeInTheDocument();
    });

    it("asks for every note on the All tab", async () => {
        // given
        renderWithProviders(<NotificationsPage />, { user: makeSessionUser(), route: "/notifications" });

        // when
        await userEvent.click(screen.getByRole("button", { name: "All" }));

        // then
        expect(queries.useNotifications).toHaveBeenLastCalledWith("all", { offset: 0, limit: 20, search: "" }, true);
        expect(screen.getByRole("button", { name: "All", pressed: true })).toBeInTheDocument();
    });

    it("offers every note when nothing is unread", () => {
        // given
        queries.useNotifications.mockReturnValue({
            list: { notifications: [], total: 0, limit: 20, offset: 0 },
            loading: false,
            error: null,
        });
        queries.useUnreadCount.mockReturnValue({ count: 0, loading: false });

        // when
        renderWithProviders(<NotificationsPage />, { user: makeSessionUser(), route: "/notifications" });

        // then
        expect(screen.getByRole("link", { name: "See every note" })).toHaveAttribute("href", "/notifications?show=all");
        expect(screen.getByRole("button", { name: "Mark all as read" })).toBeDisabled();
    });

    it("shows read notes without a mark as read on the All tab", () => {
        // given
        queries.useNotifications.mockReturnValue({
            list: { notifications: [makeNote(3, true)], total: 1, limit: 20, offset: 0 },
            loading: false,
            error: null,
        });

        // when
        renderWithProviders(<NotificationsPage />, { user: makeSessionUser(), route: "/notifications?show=all" });

        // then
        expect(queries.useNotifications).toHaveBeenCalledWith("all", { offset: 0, limit: 20, search: "" }, true);
        expect(screen.queryByRole("button", { name: "Mark as read" })).not.toBeInTheDocument();
    });
});
