import { screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { StaleVersionBanner } from "./StaleVersionBanner";

beforeEach(() => {
    vi.stubGlobal("__APP_VERSION__", "1.4.0");
});

afterEach(() => {
    vi.unstubAllGlobals();
});

describe("StaleVersionBanner", () => {
    it("stays quiet while the browser is running the version the site serves", () => {
        // when
        renderWithProviders(<StaleVersionBanner />, { siteInfo: { version: "1.4.0" } });

        // then
        expect(screen.queryByText("A new version of the site is available")).not.toBeInTheDocument();
    });

    it("asks the reader to reload when the site has moved on", () => {
        // when
        renderWithProviders(<StaleVersionBanner />, { siteInfo: { version: "1.5.0" } });

        // then
        expect(screen.getByText("A new version of the site is available")).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Reload now" })).toBeInTheDocument();
    });

    it("stays quiet on a development build", () => {
        // given
        vi.stubGlobal("__APP_VERSION__", "dev");

        // when
        renderWithProviders(<StaleVersionBanner />, { siteInfo: { version: "1.5.0" } });

        // then
        expect(screen.queryByText("A new version of the site is available")).not.toBeInTheDocument();
    });
});
