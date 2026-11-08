import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { AdminSettingsPage } from "./AdminSettingsPage";

const { useAdminSettings, useUpdateAdminSettings, useSendTestEmail, useUploadOGDefaultImage } = vi.hoisted(() => ({
    useAdminSettings: vi.fn(),
    useUpdateAdminSettings: vi.fn(),
    useSendTestEmail: vi.fn(),
    useUploadOGDefaultImage: vi.fn(),
}));

vi.mock("../../hooks/queries/admin", () => ({ useAdminSettings }));
vi.mock("../../hooks/mutations/admin", () => ({ useUpdateAdminSettings, useSendTestEmail, useUploadOGDefaultImage }));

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
    useUploadOGDefaultImage.mockReturnValue(mutation());
});

describe("AdminSettingsPage default preview image", () => {
    function savedImage(value: string) {
        useAdminSettings.mockReturnValue({
            settings: { settings: { og_default_image: value } },
            loading: false,
            error: null,
            refetch: vi.fn(),
        });
    }

    it("shows the built-in image until one is uploaded, with nothing to reset", () => {
        // when
        renderWithProviders(<AdminSettingsPage />);

        // then
        expect(screen.getByRole("img", { name: "Default preview image" })).toHaveAttribute("src", "/Featherine.jpg");
        expect(screen.queryByRole("button", { name: "Use the built-in image" })).not.toBeInTheDocument();
    });

    it("saves an uploaded image with the rest of the settings", async () => {
        // given
        const upload = mutation({
            mutate: vi.fn((_file: File, options: { onSuccess: (uploaded: { image_url: string }) => void }) => {
                options.onSuccess({ image_url: "/uploads/branding/og_default_1.jpg" });
            }),
        });
        const update = mutation();
        useUploadOGDefaultImage.mockReturnValue(upload);
        useUpdateAdminSettings.mockReturnValue(update);
        renderWithProviders(<AdminSettingsPage />);
        const file = new File(["x"], "og.jpg", { type: "image/jpeg" });

        // when
        await userEvent.upload(screen.getByLabelText("Default preview image"), file);
        await userEvent.click(screen.getByRole("button", { name: "Save 1 change" }));

        // then
        expect(upload.mutate).toHaveBeenCalledWith(file, expect.anything());
        expect(update.mutate).toHaveBeenCalledWith(
            { og_default_image: "/uploads/branding/og_default_1.jpg" },
            expect.anything(),
        );
    });

    it("goes back to the built-in image", async () => {
        // given
        const update = mutation();
        savedImage("/uploads/branding/og_default_1.jpg");
        useUpdateAdminSettings.mockReturnValue(update);
        renderWithProviders(<AdminSettingsPage />);

        // when
        await userEvent.click(screen.getByRole("button", { name: "Use the built-in image" }));
        await userEvent.click(screen.getByRole("button", { name: "Save 1 change" }));

        // then
        expect(update.mutate).toHaveBeenCalledWith({ og_default_image: "" }, expect.anything());
    });

    it("says when an upload is refused", () => {
        // given
        useUploadOGDefaultImage.mockReturnValue(mutation({ error: new Error("only jpg images are allowed") }));

        // when
        renderWithProviders(<AdminSettingsPage />);

        // then
        expect(screen.getByRole("alert")).toHaveTextContent("only jpg images are allowed");
    });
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
