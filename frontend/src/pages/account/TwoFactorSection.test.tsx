import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { TwoFactorSection } from "./TwoFactorSection";

type MutateOptions = {
    onSuccess?: (response: unknown) => void;
};

const { useTwoFactorStatus, useBeginTwoFactor, useConfirmTwoFactor, useDisableTwoFactor } = vi.hoisted(() => ({
    useTwoFactorStatus: vi.fn(),
    useBeginTwoFactor: vi.fn(),
    useConfirmTwoFactor: vi.fn(),
    useDisableTwoFactor: vi.fn(),
}));

vi.mock("../../hooks/queries/twoFactor", () => ({ useTwoFactorStatus }));
vi.mock("../../hooks/mutations/twoFactor", () => ({ useBeginTwoFactor, useConfirmTwoFactor, useDisableTwoFactor }));
vi.mock("qrcode", () => ({ toDataURL: vi.fn(() => Promise.resolve("data:image/png;base64,AAAA")) }));

function mutation(overrides: Record<string, unknown> = {}) {
    return { mutate: vi.fn(), reset: vi.fn(), isPending: false, error: null, ...overrides };
}

function statusOf(enabled: boolean | null, error: Error | null = null) {
    return { status: enabled === null ? null : { enabled }, loading: false, error, refetch: vi.fn() };
}

beforeEach(() => {
    useTwoFactorStatus.mockReturnValue(statusOf(false));
    useBeginTwoFactor.mockReturnValue(mutation());
    useConfirmTwoFactor.mockReturnValue(mutation());
    useDisableTwoFactor.mockReturnValue(mutation());
});

describe("TwoFactorSection", () => {
    it("offers to turn two-factor on when it is off", () => {
        // when
        renderWithProviders(<TwoFactorSection />);

        // then
        expect(screen.getByText(/^Off\./)).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Turn on" })).toBeInTheDocument();
    });

    it("offers to turn two-factor off when it is on", () => {
        // given
        useTwoFactorStatus.mockReturnValue(statusOf(true));

        // when
        renderWithProviders(<TwoFactorSection />);

        // then
        expect(screen.getByText(/^On\./)).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Turn off" })).toBeInTheDocument();
    });

    it("asks for the password, then shows the QR code and the key to type in by hand", async () => {
        // given
        const begin = mutation({
            mutate: vi.fn((_body: unknown, options: MutateOptions) => {
                options.onSuccess?.({ secret: "GEZDGNBVGY3TQOJQ", otpauth_uri: "otpauth://totp/x" });
            }),
        });
        useBeginTwoFactor.mockReturnValue(begin);
        renderWithProviders(<TwoFactorSection />);

        // when
        await userEvent.click(screen.getByRole("button", { name: "Turn on" }));
        await userEvent.type(screen.getByLabelText("Current password"), "graywolf1");
        await userEvent.click(screen.getByRole("button", { name: "Continue" }));

        // then
        expect(begin.mutate).toHaveBeenCalledWith({ current_password: "graywolf1" }, expect.anything());
        expect(await screen.findByRole("img", { name: /QR code/ })).toBeInTheDocument();
        expect(screen.getByText("GEZDGNBVGY3TQOJQ")).toBeInTheDocument();
    });

    it("shows a failed status check with a way to try again", () => {
        // given
        useTwoFactorStatus.mockReturnValue(statusOf(null, new Error("failed to read the two-factor status")));

        // when
        renderWithProviders(<TwoFactorSection />);

        // then
        expect(screen.getByText("failed to read the two-factor status")).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Try again" })).toBeInTheDocument();
    });
});
