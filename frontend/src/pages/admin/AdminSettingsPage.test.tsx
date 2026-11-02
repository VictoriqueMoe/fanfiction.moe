import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { AdminSettingsPage } from "./AdminSettingsPage";

const { useAdminSettings, useUpdateAdminSettings, useSendTestEmail } = vi.hoisted(() => ({
    useAdminSettings: vi.fn(),
    useUpdateAdminSettings: vi.fn(),
    useSendTestEmail: vi.fn(),
}));

vi.mock("../../hooks/queries/admin", () => ({ useAdminSettings }));
vi.mock("../../hooks/mutations/admin", () => ({ useUpdateAdminSettings, useSendTestEmail }));

function mutation(overrides: Record<string, unknown> = {}) {
    return { mutate: vi.fn(), reset: vi.fn(), isPending: false, isSuccess: false, error: null, ...overrides };
}

beforeEach(() => {
    useAdminSettings.mockReturnValue({
        settings: { settings: { site_name: "fanfiction.moe", maintenance_mode: "false", smtp_password: "********" } },
        loading: false,
        error: null,
        refetch: vi.fn(),
    });
    useUpdateAdminSettings.mockReturnValue(mutation());
    useSendTestEmail.mockReturnValue(mutation());
});

describe("AdminSettingsPage", () => {
    it("sends only the settings that changed", async () => {
        // given
        const update = mutation();
        useUpdateAdminSettings.mockReturnValue(update);
        renderWithProviders(<AdminSettingsPage />);

        // when
        await userEvent.click(screen.getByLabelText("Maintenance mode is on"));
        await userEvent.click(screen.getByRole("button", { name: "Save 1 change" }));

        // then
        expect(update.mutate).toHaveBeenCalledWith({ maintenance_mode: "true" }, expect.anything());
    });

    it("tells the admin a secret is already saved without showing it", () => {
        // when
        renderWithProviders(<AdminSettingsPage />);

        // then
        expect(screen.getByLabelText("SMTP password")).toHaveAttribute("type", "password");
        expect(screen.getAllByText("A value is saved. Type a new one to replace it.").length).toBeGreaterThan(0);
    });

    it("keeps the save button idle until something changes", () => {
        // when
        renderWithProviders(<AdminSettingsPage />);

        // then
        expect(screen.getByRole("button", { name: "No changes to save" })).toBeDisabled();
    });
});
