import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import { AccountBanners } from "./AccountBanners";

const { useResendVerification, useSessionLost } = vi.hoisted(() => ({
    useResendVerification: vi.fn(),
    useSessionLost: vi.fn(),
}));

vi.mock("../../hooks/mutations/auth", () => ({ useResendVerification }));
vi.mock("../../hooks/useSessionLost", () => ({ useSessionLost }));

function resendMutation(overrides: Record<string, unknown> = {}) {
    return { mutate: vi.fn(), isPending: false, isSuccess: false, error: null, ...overrides };
}

function unverified(graceUntil?: string) {
    return makeSessionUser({
        private: {
            display_name_locked: false,
            email_verified: false,
            verify_grace_until: graceUntil,
            email_notifications: true,
            default_profile_tab: "stories",
            theme: "",
            dms_from: "everyone",
            hide_mature: false,
            default_language: "",
            story_languages: [],
            permissions: [],
            allow_kudos: true,
            notification_popups: true,
            settings: {},
        },
    });
}

beforeEach(() => {
    useResendVerification.mockReturnValue(resendMutation());
    useSessionLost.mockReturnValue(false);
});

describe("AccountBanners", () => {
    it("shows nothing for a verified member in good standing", () => {
        // when
        const { container } = renderWithProviders(<AccountBanners />, { user: makeSessionUser() });

        // then the stack is left empty, which its stylesheet hides
        expect(container.firstElementChild).toBeEmptyDOMElement();
    });

    it("tells a member their account is locked and why", () => {
        // when
        renderWithProviders(<AccountBanners />, { user: makeSessionUser({ locked: true, lock_reason: "spam links" }) });

        // then
        expect(screen.getByText("Your account is locked")).toBeInTheDocument();
        expect(screen.getByText("Reason: spam links")).toBeInTheDocument();
    });

    it("names the date until which an unverified member can still post", () => {
        // when
        renderWithProviders(<AccountBanners />, { user: unverified("2999-01-02T12:00:00Z") });

        // then
        expect(screen.getByText("Verify your email address")).toBeInTheDocument();
        expect(screen.getByText(/everything works as normal/)).toBeInTheDocument();
    });

    it("asks for verification first once the grace period has passed", () => {
        // when
        renderWithProviders(<AccountBanners />, { user: unverified("2000-01-01T00:00:00Z") });

        // then
        expect(screen.getByText(/before you post, comment or change your account/)).toBeInTheDocument();
        expect(screen.queryByText(/everything works as normal/)).not.toBeInTheDocument();
    });

    it("sends a new verification link on request", async () => {
        // given
        const mutation = resendMutation();
        useResendVerification.mockReturnValue(mutation);
        renderWithProviders(<AccountBanners />, { user: unverified() });

        // when
        await userEvent.click(screen.getByRole("button", { name: "Send a new link" }));

        // then
        expect(mutation.mutate).toHaveBeenCalled();
    });

    it("warns a member whose session was lost to copy their writing before reloading", () => {
        // given
        useSessionLost.mockReturnValue(true);

        // when
        renderWithProviders(<AccountBanners />, { user: makeSessionUser() });

        // then
        expect(screen.getByText("You have been logged out")).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Reload now" })).toBeInTheDocument();
    });
});
