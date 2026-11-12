import { act, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, beforeAll, describe, expect, it, vi } from "vitest";
import { watchInstallPrompt } from "../../platform/installPrompt";
import { LocalStorage, STORAGE_KEYS } from "../../platform/localStore";
import { renderWithProviders } from "../../test-utils/render";
import { InstallPrompt } from "./InstallPrompt";

const IPHONE_SAFARI =
    "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1";

function offerInstall(prompt = vi.fn(() => Promise.resolve())) {
    const event = Object.assign(new Event("beforeinstallprompt", { cancelable: true }), { prompt });

    act(() => {
        window.dispatchEvent(event);
    });

    return prompt;
}

beforeAll(() => {
    watchInstallPrompt();
});

afterEach(() => {
    act(() => {
        window.dispatchEvent(new Event("appinstalled"));
    });
    vi.restoreAllMocks();
});

describe("InstallPrompt", () => {
    it("stays quiet until the browser offers to install the site", () => {
        // when
        renderWithProviders(<InstallPrompt />, { siteInfo: { site_name: "fanfiction.moe" } });

        // then
        expect(screen.queryByText("Install fanfiction.moe")).not.toBeInTheDocument();
    });

    it("opens the browser's install dialog from the Install button", async () => {
        // given
        renderWithProviders(<InstallPrompt />, { siteInfo: { site_name: "fanfiction.moe" } });
        const prompt = offerInstall();

        // when
        await userEvent.click(screen.getByRole("button", { name: "Install" }));

        // then
        expect(prompt).toHaveBeenCalledOnce();
        expect(screen.queryByText("Install fanfiction.moe")).not.toBeInTheDocument();
    });

    it("remembers a reader who says no thanks", async () => {
        // given
        const { unmount } = renderWithProviders(<InstallPrompt />, { siteInfo: { site_name: "fanfiction.moe" } });
        offerInstall();

        // when
        await userEvent.click(screen.getByRole("button", { name: "No thanks" }));
        unmount();
        renderWithProviders(<InstallPrompt />, { siteInfo: { site_name: "fanfiction.moe" } });

        // then
        expect(screen.queryByText("Install fanfiction.moe")).not.toBeInTheDocument();
        expect(LocalStorage.getString(STORAGE_KEYS.INSTALL_DISMISSED)).toBe("yes");
    });

    it("tells iPhone readers how to add the site to their home screen", () => {
        // given
        vi.spyOn(window.navigator, "userAgent", "get").mockReturnValue(IPHONE_SAFARI);

        // when
        renderWithProviders(<InstallPrompt />, { siteInfo: { site_name: "fanfiction.moe" } });

        // then
        expect(screen.getByText("Install fanfiction.moe")).toBeInTheDocument();
        expect(screen.getByText(/Tap Share, then Add to Home Screen/)).toBeInTheDocument();
        expect(screen.queryByRole("button", { name: "Install" })).not.toBeInTheDocument();
    });
});
