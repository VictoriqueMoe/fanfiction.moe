import { screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { LocalStorage, STORAGE_KEYS } from "../../platform/localStore";
import { makeAnnouncement } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import { AnnouncementsLink } from "./AnnouncementsLink";

const queries = vi.hoisted(() => ({ useLatestAnnouncement: vi.fn() }));

vi.mock("../../hooks/queries/announcements", () => queries);

beforeEach(() => {
    queries.useLatestAnnouncement.mockReturnValue({ announcement: makeAnnouncement(), loading: false, error: null });
});

describe("AnnouncementsLink", () => {
    it("marks the link while the reader has not seen the newest announcement", () => {
        // when
        renderWithProviders(<AnnouncementsLink />);

        // then
        expect(screen.getByRole("link", { name: "Announcements, something new" })).toHaveAttribute(
            "href",
            "/announcements",
        );
        expect(screen.getByText("New")).toBeInTheDocument();
    });

    it("leaves the mark off once the reader has seen it", () => {
        // given
        LocalStorage.setString(STORAGE_KEYS.ANNOUNCEMENT_SEEN, "announcement-1");

        // when
        renderWithProviders(<AnnouncementsLink />);

        // then
        expect(screen.getByRole("link", { name: "Announcements" })).toBeInTheDocument();
        expect(screen.queryByText("New")).not.toBeInTheDocument();
    });

    it("leaves the mark off while nothing has been announced", () => {
        // given
        queries.useLatestAnnouncement.mockReturnValue({ announcement: null, loading: false, error: null });

        // when
        renderWithProviders(<AnnouncementsLink />);

        // then
        expect(screen.queryByText("New")).not.toBeInTheDocument();
    });
});
