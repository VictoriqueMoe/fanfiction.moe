import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { useTheme } from "../hooks/useTheme";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";
import { makeAuthContext, makeSessionUser } from "../test-utils/fixtures";
import { ThemeProvider } from "./ThemeContext";

const auth = vi.hoisted(() => ({ useAuth: vi.fn() }));
const saved = vi.hoisted(() => ({ saveSettings: vi.fn() }));

vi.mock("../hooks/useAuth", () => auth);
vi.mock("../hooks/useSiteInfo", () => ({ useSiteInfoState: () => ({ siteInfo: null }) }));
vi.mock("../hooks/mutations/profile", () => ({ useSaveSettings: () => ({ mutate: saved.saveSettings }) }));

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

function AppearancePicker() {
    const { preference, setPreference, textSize, setTextSize } = useTheme();

    return (
        <>
            <button
                type="button"
                onClick={() => {
                    setPreference("dark");
                }}
            >
                {preference}
            </button>
            <button
                type="button"
                onClick={() => {
                    setTextSize("large");
                }}
            >
                {textSize}
            </button>
        </>
    );
}

beforeEach(() => {
    saved.saveSettings.mockReset();
    document.documentElement.removeAttribute("data-font");
    document.documentElement.removeAttribute("data-theme");
    document.documentElement.removeAttribute("data-text-size");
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
        expect(saved.saveSettings).toHaveBeenCalledWith({ font: "atkinson" });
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
        expect(saved.saveSettings).not.toHaveBeenCalled();
        expect(LocalStorage.getString(STORAGE_KEYS.FONT)).toBe("atkinson");
    });

    it("uses light or dark and the text size saved on the account over this device's", () => {
        // given
        LocalStorage.setString(STORAGE_KEYS.THEME, "light");
        LocalStorage.setString(STORAGE_KEYS.TEXT_SIZE, "small");
        const user = makeSessionUser();
        auth.useAuth.mockReturnValue(
            makeAuthContext({
                user: { ...user, private: { ...user.private, settings: { colour_scheme: "dark", text_size: "huge" } } },
            }),
        );

        // when
        render(
            <ThemeProvider>
                <AppearancePicker />
            </ThemeProvider>,
        );

        // then
        expect(screen.getByRole("button", { name: "dark" })).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "huge" })).toBeInTheDocument();
        expect(document.documentElement).toHaveAttribute("data-theme", "dark");
        expect(document.documentElement).toHaveAttribute("data-text-size", "huge");
    });

    it("saves light or dark and the text size picked while signed in to the account", async () => {
        // given
        auth.useAuth.mockReturnValue(makeAuthContext({ user: makeSessionUser() }));
        render(
            <ThemeProvider>
                <AppearancePicker />
            </ThemeProvider>,
        );

        // when
        await userEvent.click(screen.getByRole("button", { name: "system" }));
        await userEvent.click(screen.getByRole("button", { name: "medium" }));

        // then
        expect(saved.saveSettings).toHaveBeenCalledWith({ colour_scheme: "dark" });
        expect(saved.saveSettings).toHaveBeenCalledWith({ text_size: "large" });
        expect(LocalStorage.getString(STORAGE_KEYS.TEXT_SIZE)).toBe("large");
        expect(document.documentElement).toHaveAttribute("data-text-size", "large");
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
