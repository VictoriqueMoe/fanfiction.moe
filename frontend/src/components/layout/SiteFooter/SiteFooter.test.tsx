import { screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../../test-utils/render";
import { SiteFooter } from "./SiteFooter";

vi.mock("../../../hooks/queries/announcements", () => ({ useLatestAnnouncement: () => ({ announcement: null }) }));

describe("SiteFooter", () => {
    it("groups its links under headings", () => {
        // when
        renderWithProviders(<SiteFooter />, { siteInfo: { app_download_url: "https://example.com/app" } });

        // then
        const linksIn = (group: string) =>
            within(screen.getByRole("region", { name: group }))
                .getAllByRole("link")
                .map(link => link.textContent);
        expect(linksIn("The site")).toEqual(["About", "Announcements", "Help"]);
        expect(linksIn("Rules")).toEqual(["Terms", "Privacy", "Content policy"]);
        expect(linksIn("Get the app")).toEqual(["Android app"]);
        expect(linksIn("Credits")).toEqual([
            "Source code on GitHub",
            "Comic data from Comic Vine",
            "TV data from TVmaze",
        ]);
        expect(screen.getByRole("link", { name: "Android app" })).toHaveAttribute("href", "/app");
    });

    it("leaves the app out until it can be downloaded", () => {
        // when
        renderWithProviders(<SiteFooter />, { siteInfo: { app_download_url: "" } });

        // then
        expect(screen.queryByText("Get the app")).not.toBeInTheDocument();
        expect(screen.queryByRole("link", { name: "Android app" })).not.toBeInTheDocument();
    });
});
