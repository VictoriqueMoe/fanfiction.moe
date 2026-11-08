import { screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { LegalPage } from "./LegalPage";

vi.mock("../../hooks/queries/profile", () => ({ useStaff: () => ({ staff: [] }) }));

describe("LegalPage", () => {
    it("shows the help page at its own address", () => {
        // when
        renderWithProviders(<LegalPage />, { route: "/help" });

        // then
        expect(screen.getByRole("heading", { level: 1, name: "Help" })).toBeInTheDocument();
        expect(screen.getByRole("heading", { name: "Finding stories" })).toBeInTheDocument();
    });
});
