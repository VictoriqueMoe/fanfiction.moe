import { screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { LocalStorage, STORAGE_KEYS } from "../../platform/localStore";
import { makeAnnouncement } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import { AnnouncementPage } from "./AnnouncementPage";

const queries = vi.hoisted(() => ({ useAnnouncement: vi.fn() }));

vi.mock("../../hooks/queries/announcements", () => queries);
vi.mock("../../components/CommentsSection/CommentsSection", () => ({
    CommentsSection: ({ target }: { target: { kind: string; id: string } }) => (
        <p>
            Comments on {target.kind} {target.id}
        </p>
    ),
}));

function renderAnnouncement() {
    return renderWithProviders(<AnnouncementPage />, {
        route: "/announcements/announcement-1",
        path: "/announcements/:id",
    });
}

beforeEach(() => {
    queries.useAnnouncement.mockReturnValue({
        announcement: makeAnnouncement({ updated_at: "2026-11-11T09:00:00Z" }),
        loading: false,
        error: null,
    });
});

describe("AnnouncementPage", () => {
    it("shows the announcement, who wrote it, that it was edited, and its comments", () => {
        // when
        renderAnnouncement();

        // then
        expect(queries.useAnnouncement).toHaveBeenCalledWith("announcement-1");
        expect(screen.getByRole("heading", { name: "Doors open" })).toBeInTheDocument();
        const byline = screen.getByRole("link", { name: "Victorica" });
        expect(byline).toHaveAttribute("href", "/users/victorica");
        expect(byline.closest("p")).toHaveTextContent(/Victorica, .*, edited /);
        expect(screen.getByText("nine")).toBeInTheDocument();
        expect(screen.getByText("Comments on announcement announcement-1")).toBeInTheDocument();
    });

    it("counts the announcement as seen", () => {
        // when
        renderAnnouncement();

        // then
        expect(LocalStorage.getString(STORAGE_KEYS.ANNOUNCEMENT_SEEN)).toBe("announcement-1");
    });

    it("shows the not-found page for an announcement that is gone", () => {
        // given
        queries.useAnnouncement.mockReturnValue({
            announcement: null,
            loading: false,
            error: Object.assign(new Error("announcement not found"), { status: 404 }),
        });

        // when
        renderAnnouncement();

        // then
        expect(screen.getByText("Page not found")).toBeInTheDocument();
        expect(LocalStorage.getString(STORAGE_KEYS.ANNOUNCEMENT_SEEN)).toBeNull();
    });
});
