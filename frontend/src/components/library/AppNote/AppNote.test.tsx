import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../../test-utils/render";
import { AppNote } from "./AppNote";

const WINDOWS = "Mozilla/5.0 (Windows NT 10.0; Win64; x64)";
const ANDROID_CHROME = "Mozilla/5.0 (Linux; Android 16; Pixel 9) Chrome/150.0.0.0 Mobile Safari/537.36";
const APP_DOWNLOAD = "https://github.com/VictoriqueMoe/fanfiction.moe/releases/latest";

afterEach(() => {
    vi.restoreAllMocks();
});

describe("AppNote", () => {
    it("leads to the page about the app", () => {
        // given
        vi.spyOn(window.navigator, "userAgent", "get").mockReturnValue(WINDOWS);

        // when
        renderWithProviders(<AppNote />, { siteInfo: { app_download_url: APP_DOWNLOAD } });

        // then
        expect(screen.getByRole("heading", { name: "There is an Android app" })).toBeInTheDocument();
        expect(screen.getByRole("link", { name: "See the app" })).toHaveAttribute("href", "/app");
    });

    it("stays away once it has been dismissed", async () => {
        // given
        const { unmount } = renderWithProviders(<AppNote />, { siteInfo: { app_download_url: APP_DOWNLOAD } });

        // when
        await userEvent.click(screen.getByRole("button", { name: "Dismiss" }));
        unmount();
        renderWithProviders(<AppNote />, { siteInfo: { app_download_url: APP_DOWNLOAD } });

        // then
        expect(screen.queryByText("There is an Android app")).not.toBeInTheDocument();
    });

    it.each([
        { name: "before the app can be downloaded", userAgent: WINDOWS, url: "" },
        { name: "on Android, where the banner offers the app", userAgent: ANDROID_CHROME, url: APP_DOWNLOAD },
    ])("is not shown $name", ({ userAgent, url }) => {
        // given
        vi.spyOn(window.navigator, "userAgent", "get").mockReturnValue(userAgent);

        // when
        renderWithProviders(<AppNote />, { siteInfo: { app_download_url: url } });

        // then
        expect(screen.queryByText("There is an Android app")).not.toBeInTheDocument();
    });
});
