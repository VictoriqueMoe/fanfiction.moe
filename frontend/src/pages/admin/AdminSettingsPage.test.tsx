import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { SETTING_SECTIONS } from "../../domain/adminSettings";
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

const LIMIT_FIELDS = SETTING_SECTIONS.flatMap(section => section.fields).filter(field => field.kind === "limit");

const SAVED_LIMITS = Object.fromEntries(LIMIT_FIELDS.map(field => [field.key, "10"]));

function savedSettings(settings: Record<string, string>) {
    useAdminSettings.mockReturnValue({
        settings: { settings: { ...SAVED_LIMITS, ...settings } },
        loading: false,
        error: null,
        refetch: vi.fn(),
    });
}

beforeEach(() => {
    useAdminSettings.mockReturnValue({
        settings: {
            settings: {
                ...SAVED_LIMITS,
                site_name: "fanfiction.moe",
                maintenance_mode: "false",
                email_provider: "smtp",
                smtp_password: "********",
            },
        },
        loading: false,
        error: null,
        refetch: vi.fn(),
    });
    useUpdateAdminSettings.mockReturnValue(mutation());
    useSendTestEmail.mockReturnValue(mutation());
    useUploadOGDefaultImage.mockReturnValue(mutation());
});

describe("AdminSettingsPage email provider", () => {
    it("shows only the fields of the chosen provider", async () => {
        // given
        renderWithProviders(<AdminSettingsPage />);
        expect(screen.getByLabelText("SMTP host")).toBeInTheDocument();
        expect(screen.queryByLabelText("Cloudflare account ID")).not.toBeInTheDocument();

        // when
        await userEvent.selectOptions(screen.getByLabelText("Send email through"), "cloudflare");

        // then
        expect(screen.getByLabelText("Cloudflare account ID")).toBeInTheDocument();
        expect(screen.queryByLabelText("SMTP host")).not.toBeInTheDocument();
    });
});

describe("AdminSettingsPage fields that depend on another setting", () => {
    it("shows the Turnstile keys once the check is on", async () => {
        // given
        renderWithProviders(<AdminSettingsPage />);
        expect(screen.queryByLabelText("Turnstile site key")).not.toBeInTheDocument();

        // when
        await userEvent.click(screen.getByLabelText("Ask for the Turnstile check"));

        // then
        expect(screen.getByLabelText("Turnstile site key")).toBeInTheDocument();
        expect(screen.getByLabelText("Turnstile secret key")).toBeInTheDocument();
    });

    it("shows the S3 fields once S3 is chosen", async () => {
        // given
        renderWithProviders(<AdminSettingsPage />);
        expect(screen.queryByLabelText("Bucket")).not.toBeInTheDocument();

        // when
        await userEvent.selectOptions(screen.getByLabelText("Store new uploads in"), "s3");

        // then
        expect(screen.getByLabelText("Bucket")).toBeInTheDocument();
        expect(screen.getByLabelText("Secret access key")).toBeInTheDocument();
    });

    it("hides only the DroneBL classes while DroneBL is off, because the allowlist and crawler feeds still apply", async () => {
        // given
        renderWithProviders(<AdminSettingsPage />);

        // then
        expect(screen.queryByLabelText("Ignore these DroneBL classes")).not.toBeInTheDocument();
        expect(screen.getByLabelText("Always allow these addresses")).toBeInTheDocument();
        expect(screen.getByLabelText("Search crawler address feeds")).toBeInTheDocument();

        // when
        await userEvent.click(screen.getByLabelText("Check visitors against DroneBL"));

        // then
        expect(screen.getByLabelText("Ignore these DroneBL classes")).toBeInTheDocument();
    });
});

describe("AdminSettingsPage rate limits", () => {
    const toggle = () => screen.getByRole("checkbox", { name: "Uploads per minute is on" });
    const save = () => screen.getByRole("button", { name: "Save 1 change" });

    it("gives every rate limit its own toggle", () => {
        // when
        renderWithProviders(<AdminSettingsPage />);

        // then
        expect(LIMIT_FIELDS).toHaveLength(8);
        for (const field of LIMIT_FIELDS) {
            expect(screen.getByRole("checkbox", { name: `${field.label} is on` })).toBeChecked();
        }
    });

    it("turns a limit off", async () => {
        // given
        const update = mutation();
        useUpdateAdminSettings.mockReturnValue(update);
        renderWithProviders(<AdminSettingsPage />);

        // when
        await userEvent.click(toggle());
        await userEvent.click(save());

        // then
        expect(screen.getByLabelText("Uploads per minute")).toBeDisabled();
        expect(update.mutate).toHaveBeenCalledWith({ rate_limit_uploads: "0" }, expect.anything());
    });

    it("brings the number back when a limit is turned on again before saving", async () => {
        // given
        renderWithProviders(<AdminSettingsPage />);

        // when
        await userEvent.click(toggle());
        await userEvent.click(toggle());

        // then
        expect(screen.getByLabelText("Uploads per minute")).toHaveValue("10");
        expect(screen.getByRole("button", { name: "No changes to save" })).toBeDisabled();
    });

    it("shows a saved-off limit as off", () => {
        // given
        savedSettings({ rate_limit_uploads: "0" });

        // when
        renderWithProviders(<AdminSettingsPage />);

        // then
        expect(toggle()).not.toBeChecked();
        expect(screen.getByLabelText("Uploads per minute")).toHaveValue("");
    });

    it("asks for a number before turning on a limit that has none", async () => {
        // given
        const update = mutation();
        useUpdateAdminSettings.mockReturnValue(update);
        savedSettings({ rate_limit_uploads: "0" });
        renderWithProviders(<AdminSettingsPage />);

        // when it is turned on and saved with the box empty
        await userEvent.click(toggle());
        await userEvent.click(save());

        // then nothing is sent
        expect(update.mutate).not.toHaveBeenCalled();

        // when a number is typed
        await userEvent.type(screen.getByLabelText("Uploads per minute"), "30");
        await userEvent.click(save());

        // then
        expect(update.mutate).toHaveBeenCalledWith({ rate_limit_uploads: "30" }, expect.anything());
    });
});

describe("AdminSettingsPage default preview image", () => {
    function savedImage(value: string) {
        savedSettings({ og_default_image: value });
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
