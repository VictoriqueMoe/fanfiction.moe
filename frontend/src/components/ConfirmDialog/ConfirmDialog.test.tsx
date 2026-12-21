import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { ConfirmDialog, type ConfirmDialogProps } from "./ConfirmDialog";

function renderDialog(overrides: Partial<ConfirmDialogProps> = {}) {
    const props: ConfirmDialogProps = {
        isOpen: true,
        title: "Delete chapter 3?",
        confirm: "Delete the chapter",
        keep: "Keep it",
        pending: false,
        error: null,
        fallback: "The chapter could not be deleted.",
        onConfirm: vi.fn(),
        onClose: vi.fn(),
        ...overrides,
    };

    renderWithProviders(
        <ConfirmDialog {...props}>
            <p>This cannot be undone.</p>
        </ConfirmDialog>,
    );

    return props;
}

describe("ConfirmDialog", () => {
    it("asks the question and acts only on the confirming button", async () => {
        // given
        const user = userEvent.setup();
        const { onConfirm, onClose } = renderDialog();

        // when
        await user.click(screen.getByRole("button", { name: "Delete the chapter" }));

        // then
        expect(screen.getByRole("dialog", { name: "Delete chapter 3?" })).toHaveTextContent("This cannot be undone.");
        expect(onConfirm).toHaveBeenCalledTimes(1);
        expect(onClose).not.toHaveBeenCalled();
    });

    it("closes without acting when the answer is no", async () => {
        // given
        const user = userEvent.setup();
        const { onConfirm, onClose } = renderDialog();

        // when
        await user.click(screen.getByRole("button", { name: "Keep it" }));

        // then
        expect(onClose).toHaveBeenCalledTimes(1);
        expect(onConfirm).not.toHaveBeenCalled();
    });

    it("says why it failed", () => {
        // when
        renderDialog({ error: new Error("") });

        // then
        expect(screen.getByRole("alert")).toHaveTextContent("The chapter could not be deleted.");
    });

    it("cannot be pressed twice or closed while it works", async () => {
        // given
        const user = userEvent.setup();
        const { onClose } = renderDialog({ pending: true });

        // when
        await user.keyboard("{Escape}");

        // then
        expect(screen.getByRole("button", { name: "Delete the chapter" })).toBeDisabled();
        expect(screen.getByRole("button", { name: "Keep it" })).toBeDisabled();
        expect(onClose).not.toHaveBeenCalled();
    });

    it("shows nothing while closed", () => {
        // when
        renderDialog({ isOpen: false });

        // then
        expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    });
});
