import { screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { LocalStorage, STORAGE_KEYS } from "../../platform/localStore";
import { makeAnnouncement } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import { AnnouncementsPage } from "./AnnouncementsPage";

const queries = vi.hoisted(() => ({ useAnnouncements: vi.fn(), useLatestAnnouncement: vi.fn() }));

vi.mock("../../hooks/queries/announcements", () => queries);

const pinned = makeAnnouncement({ id: "a-pinned", title: "House rules", pinned: true, comment_count: 2 });
const newest = makeAnnouncement({ id: "a-newest", title: "Doors open", author: null });

beforeEach(() => {
    queries.useAnnouncements.mockReturnValue({
        announcements: { announcements: [pinned, newest], total: 2, limit: 20, offset: 0 },
        loading: false,
        error: null,
    });
    queries.useLatestAnnouncement.mockReturnValue({ announcement: pinned, loading: false, error: null });
});

describe("AnnouncementsPage", () => {
    it("lists each announcement with a link, who wrote it and a short excerpt", () => {
        // when
        renderWithProviders(<AnnouncementsPage />);

        // then
        const rules = screen.getByRole("article", { name: "House rules" });
        expect(within(rules).getByRole("link", { name: "House rules" })).toHaveAttribute(
            "href",
            "/announcements/a-pinned",
        );
        expect(within(rules).getByText("Pinned")).toBeInTheDocument();
        expect(rules).toHaveTextContent("Victorica");
        expect(rules).toHaveTextContent("2 comments");
        expect(within(rules).getByText("The library opens at nine .")).toBeInTheDocument();
        expect(screen.getByRole("article", { name: "Doors open" })).toHaveTextContent("A former member of staff");
    });

    it("counts the newest announcement as seen once the list is opened", () => {
        // when
        renderWithProviders(<AnnouncementsPage />);

        // then
        expect(LocalStorage.getString(STORAGE_KEYS.ANNOUNCEMENT_SEEN)).toBe("a-pinned");
    });

    it("says so when nothing has been announced", () => {
        // given
        queries.useAnnouncements.mockReturnValue({
            announcements: { announcements: [], total: 0, limit: 20, offset: 0 },
            loading: false,
            error: null,
        });
        queries.useLatestAnnouncement.mockReturnValue({ announcement: null, loading: false, error: null });

        // when
        renderWithProviders(<AnnouncementsPage />);

        // then
        expect(screen.getByText("Nothing has been announced yet.")).toBeInTheDocument();
        expect(LocalStorage.getString(STORAGE_KEYS.ANNOUNCEMENT_SEEN)).toBeNull();
    });
});
