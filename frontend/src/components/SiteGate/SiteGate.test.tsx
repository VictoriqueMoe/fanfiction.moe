import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { SiteGate } from "./SiteGate";

describe("SiteGate", () => {
    it("shows the site once the site info has loaded", () => {
        // when
        renderWithProviders(<SiteGate>the archive</SiteGate>);

        // then
        expect(screen.getByText("the archive")).toBeInTheDocument();
    });

    it("says it is loading while the site info is on its way", () => {
        // when
        renderWithProviders(<SiteGate>the archive</SiteGate>, {
            siteInfoContext: { siteInfo: null, loading: true },
        });

        // then
        expect(screen.getByRole("status")).toHaveTextContent("Loading");
        expect(screen.queryByText("the archive")).not.toBeInTheDocument();
    });

    it("explains a failed load and retries on request instead of leaving a blank page", async () => {
        // given
        const retry = vi.fn(() => Promise.resolve());
        renderWithProviders(<SiteGate>the archive</SiteGate>, {
            siteInfoContext: { siteInfo: null, loading: false, error: new Error("server down"), retry },
        });

        // when
        await userEvent.click(screen.getByRole("button", { name: "Try again" }));

        // then
        expect(screen.getByRole("heading", { name: "This site could not load" })).toBeInTheDocument();
        expect(screen.getByRole("alert")).toHaveTextContent("server down");
        expect(retry).toHaveBeenCalledOnce();
    });
});
