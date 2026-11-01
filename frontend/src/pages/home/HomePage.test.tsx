import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { HomePage } from "./HomePage";

describe("HomePage", () => {
    it("names the site and its description from the site info", () => {
        // when
        renderWithProviders(<HomePage />, {
            siteInfo: { site_name: "fanfiction.moe", site_description: "an archive", version: "abc123" },
        });

        // then
        expect(screen.getByRole("heading", { name: "fanfiction.moe" })).toBeInTheDocument();
        expect(screen.getByText("an archive")).toBeInTheDocument();
        expect(screen.getByText("Version abc123")).toBeInTheDocument();
    });

    it("leaves out an empty description", () => {
        // when
        renderWithProviders(<HomePage />, { siteInfo: { site_description: "" } });

        // then
        expect(screen.queryByText("an archive")).not.toBeInTheDocument();
    });
});
