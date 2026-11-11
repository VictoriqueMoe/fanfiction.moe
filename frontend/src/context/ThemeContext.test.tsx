import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useTheme } from "../hooks/useTheme";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";
import { makeAuthContext, makeSessionUser } from "../test-utils/fixtures";
import { ThemeProvider } from "./ThemeContext";

const auth = vi.hoisted(() => ({ useAuth: vi.fn() }));
const saved = vi.hoisted(() => ({ saveSetting: vi.fn() }));

vi.mock("../hooks/useAuth", () => auth);
vi.mock("../hooks/useSiteInfo", () => ({ useSiteInfoState: () => ({ siteInfo: null }) }));
vi.mock("../hooks/mutations/profile", () => ({ useSaveSetting: () => ({ mutate: saved.saveSetting }) }));

function FontPicker() {
    const { font, setFont } = useTheme();

    return (
        <button
            type="button"
            onClick={() => {
                setFont("atkinson");
            }}
        >
            {font}
        </button>
    );
}

beforeEach(() => {
    saved.saveSetting.mockReset();
    document.documentElement.removeAttribute("data-font");
});

describe("ThemeProvider", () => {
    it("uses the font saved on the account over the one picked on this device", () => {
        // given
        LocalStorage.setString(STORAGE_KEYS.FONT, "lexend");
        const user = makeSessionUser();
        auth.useAuth.mockReturnValue(
            makeAuthContext({ user: { ...user, private: { ...user.private, settings: { font: "opendyslexic" } } } }),
        );

        // when
        render(
            <ThemeProvider>
                <FontPicker />
            </ThemeProvider>,
        );

        // then
        expect(screen.getByRole("button")).toHaveTextContent("opendyslexic");
        expect(document.documentElement).toHaveAttribute("data-font", "opendyslexic");
    });

    it("saves a font picked while signed in to the account and to this device", async () => {
        // given
        auth.useAuth.mockReturnValue(makeAuthContext({ user: makeSessionUser() }));
        render(
            <ThemeProvider>
                <FontPicker />
            </ThemeProvider>,
        );

        // when
        await userEvent.click(screen.getByRole("button"));

        // then
        expect(saved.saveSetting).toHaveBeenCalledWith({ key: "font", value: "atkinson" });
        expect(LocalStorage.getString(STORAGE_KEYS.FONT)).toBe("atkinson");
        expect(document.documentElement).toHaveAttribute("data-font", "atkinson");
    });

    it("keeps a signed-out visitor's font on their device only", async () => {
        // given
        auth.useAuth.mockReturnValue(makeAuthContext({ user: null }));
        render(
            <ThemeProvider>
                <FontPicker />
            </ThemeProvider>,
        );

        // when
        await userEvent.click(screen.getByRole("button"));

        // then
        expect(saved.saveSetting).not.toHaveBeenCalled();
        expect(LocalStorage.getString(STORAGE_KEYS.FONT)).toBe("atkinson");
    });

    it("leaves the site's own fonts in place by default", () => {
        // given
        auth.useAuth.mockReturnValue(makeAuthContext({ user: null }));

        // when
        render(
            <ThemeProvider>
                <FontPicker />
            </ThemeProvider>,
        );

        // then
        expect(screen.getByRole("button")).toHaveTextContent("site");
        expect(document.documentElement).not.toHaveAttribute("data-font");
    });
});
