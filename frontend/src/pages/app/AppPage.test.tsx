import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { AppPage } from "./AppPage";

const APP_DOWNLOAD = "https://github.com/VictoriqueMoe/fanfiction.moe/releases/latest";

describe("AppPage", () => {
    it("leads to the download and names the newest version", () => {
        // when
        renderWithProviders(<AppPage />, {
            siteInfo: { app_download_url: APP_DOWNLOAD, app_latest_version: "1.0.0" },
        });

        // then
        expect(screen.getByRole("link", { name: "Download the app" })).toHaveAttribute("href", APP_DOWNLOAD);
        expect(screen.getByText(/The newest version is 1\.0\.0\./)).toBeInTheDocument();
    });

    it("says the app is not ready when there is no download address", () => {
        // when
        renderWithProviders(<AppPage />, { siteInfo: { app_download_url: "", app_latest_version: "" } });

        // then
        expect(screen.getByText("The app is not ready to download yet.")).toBeInTheDocument();
        expect(screen.queryByRole("link", { name: "Download the app" })).not.toBeInTheDocument();
        expect(screen.queryByText(/The newest version is/)).not.toBeInTheDocument();
    });
});
