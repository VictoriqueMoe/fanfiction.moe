import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { AnnouncedBy } from "./AnnouncedBy";

describe("AnnouncedBy", () => {
    it("names the member of staff who wrote it, linked to their profile", () => {
        // when
        renderWithProviders(<AnnouncedBy author={{ id: "u1", username: "victorica", display_name: "Victorica" }} />);

        // then
        expect(screen.getByRole("link", { name: "Victorica" })).toHaveAttribute("href", "/users/victorica");
    });

    it("says who wrote it once their account is gone", () => {
        // when
        renderWithProviders(<AnnouncedBy author={null} />);

        // then
        expect(screen.getByText("A former member of staff")).toBeInTheDocument();
        expect(screen.queryByRole("link")).not.toBeInTheDocument();
    });
});
