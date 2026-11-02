import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { TwoFactorPage } from "./TwoFactorPage";

type VerifyOptions = {
    onSuccess?: () => void;
};

const { useVerifyTwoFactor } = vi.hoisted(() => ({ useVerifyTwoFactor: vi.fn() }));

vi.mock("../../hooks/mutations/twoFactor", () => ({ useVerifyTwoFactor }));

function verifyMutation(overrides: Record<string, unknown> = {}) {
    return { mutate: vi.fn(), reset: vi.fn(), isPending: false, error: null, ...overrides };
}

function renderTwoFactor(routeState?: unknown) {
    return renderWithProviders(
        <Routes>
            <Route path="/login/verify" element={<TwoFactorPage />} />
            <Route path="/stories/new" element={<p>post a story page</p>} />
        </Routes>,
        { route: "/login/verify", routeState },
    );
}

beforeEach(() => {
    useVerifyTwoFactor.mockReturnValue(verifyMutation());
});

describe("TwoFactorPage", () => {
    it("asks for the code before sending anything", async () => {
        // given
        const mutation = verifyMutation();
        useVerifyTwoFactor.mockReturnValue(mutation);
        renderTwoFactor();

        // when
        await userEvent.click(screen.getByRole("button", { name: "Verify" }));

        // then the summary and the field both say what is missing
        const alerts = screen.getAllByRole("alert").map(alert => alert.textContent);
        expect(alerts).toEqual([
            "Enter the 6-digit code from your authenticator app.",
            "Enter the 6-digit code from your authenticator app.",
        ]);
        expect(mutation.mutate).not.toHaveBeenCalled();
    });

    it("sends the code with the trust choice and lands where the member was going", async () => {
        // given
        const mutation = verifyMutation({
            mutate: vi.fn((_body: unknown, options: VerifyOptions) => {
                options.onSuccess?.();
            }),
        });
        useVerifyTwoFactor.mockReturnValue(mutation);
        renderTwoFactor({ from: "/stories/new" });

        // when
        await userEvent.type(screen.getByLabelText("Security code"), "081804");
        await userEvent.click(screen.getByLabelText(/Trust this device/));
        await userEvent.click(screen.getByRole("button", { name: "Verify" }));

        // then
        expect(mutation.mutate).toHaveBeenCalledWith({ code: "081804", trust_device: true }, expect.anything());
        expect(await screen.findByText("post a story page")).toBeInTheDocument();
    });

    it("switches to a recovery code for someone who lost their phone", async () => {
        // given
        renderTwoFactor();

        // when
        await userEvent.click(screen.getByRole("button", { name: "Lost your phone? Use a recovery code" }));

        // then
        expect(screen.getByRole("heading", { level: 1, name: "Use a recovery code" })).toBeInTheDocument();
        expect(screen.getByLabelText("Recovery code")).toBeInTheDocument();
    });

    it("sends the member back to log in again once the attempt has expired", () => {
        // given
        useVerifyTwoFactor.mockReturnValue(
            verifyMutation({
                error: Object.assign(new Error("signing in took too long, sign in again"), {
                    status: 401,
                    code: "two_factor_expired",
                }),
            }),
        );

        // when
        renderTwoFactor();

        // then
        expect(screen.getByRole("alert")).toHaveTextContent("Logging in took too long");
        expect(screen.getByRole("link", { name: "Log in again" })).toHaveAttribute("href", "/login");
        expect(screen.queryByRole("button", { name: "Verify" })).not.toBeInTheDocument();
    });
});
