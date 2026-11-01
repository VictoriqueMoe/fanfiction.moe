import { screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { HomePage } from "./HomePage";

describe("HomePage", () => {
    it("leads with the site description when the site has one", () => {
        // when
        renderWithProviders(<HomePage />, { siteInfo: { site_description: "Stories, kept safe." } });

        // then
        expect(screen.getByRole("heading", { level: 1, name: "Stories, kept safe." })).toBeInTheDocument();
    });

    it("falls back to the archive's own promise when the description is empty", () => {
        // when
        renderWithProviders(<HomePage />, { siteInfo: { site_description: "" } });

        // then
        expect(
            screen.getByRole("heading", { level: 1, name: "A fanfiction archive that keeps your stories yours." }),
        ).toBeInTheDocument();
    });

    it("shows the four most recently updated stories", () => {
        // when
        renderWithProviders(<HomePage />);

        // then
        const recent = screen.getByRole("region", { name: "Recently updated" });
        expect(within(recent).getAllByRole("article")).toHaveLength(4);
    });

    it("offers every media type to browse", () => {
        // when
        renderWithProviders(<HomePage />);

        // then
        const media = screen.getByRole("navigation", { name: "Media types" });
        expect(within(media).getByRole("link", { name: "Anime & Manga" })).toHaveAttribute("href", "/browse/anime");
    });
});
