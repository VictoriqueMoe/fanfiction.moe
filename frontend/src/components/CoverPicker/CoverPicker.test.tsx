import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { CoverPicker } from "./CoverPicker";

const CURRENT = "/uploads/covers/lamps.webp";

beforeEach(() => {
    Object.assign(URL, { createObjectURL: () => "blob:chosen", revokeObjectURL: vi.fn() });
});

describe("CoverPicker", () => {
    it("offers to add a cover to a story without one", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        const file = new File(["png"], "lamps.png", { type: "image/png" });
        const { container } = render(<CoverPicker current={null} value={{ kind: "keep" }} onChange={onChange} />);
        const picker = container.querySelector<HTMLInputElement>("input[type=file]");
        if (picker === null) {
            throw new Error("the cover picker is missing");
        }

        // when
        await user.upload(picker, file);

        // then
        expect(screen.getByText("No cover yet.")).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Add a cover" })).toBeInTheDocument();
        expect(screen.queryByRole("button", { name: "Remove the cover" })).not.toBeInTheDocument();
        expect(onChange).toHaveBeenCalledWith({ kind: "replace", file });
    });

    it("shows a newly chosen picture in place of the current cover until the story is saved", () => {
        // when
        const { container } = render(
            <CoverPicker
                current={CURRENT}
                value={{ kind: "replace", file: new File(["png"], "lamps.png", { type: "image/png" }) }}
                onChange={vi.fn()}
            />,
        );

        // then
        expect(container.querySelector("img")).toHaveAttribute("src", "blob:chosen");
        expect(screen.getByText("lamps.png becomes the cover when you post or save the story.")).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Keep the old cover" })).toBeInTheDocument();
    });

    it("takes the current cover off, and puts it back", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        const { container, rerender } = render(
            <CoverPicker current={CURRENT} value={{ kind: "keep" }} onChange={onChange} />,
        );
        expect(container.querySelector("img")).toHaveAttribute("src", CURRENT);

        // when
        await user.click(screen.getByRole("button", { name: "Remove the cover" }));

        // then
        expect(onChange).toHaveBeenLastCalledWith({ kind: "remove" });

        // when
        rerender(<CoverPicker current={CURRENT} value={{ kind: "remove" }} onChange={onChange} />);
        await user.click(screen.getByRole("button", { name: "Keep the cover" }));

        // then
        expect(container.querySelector("img")).toBeNull();
        expect(screen.getByText("The cover is taken off when you save the story.")).toBeInTheDocument();
        expect(onChange).toHaveBeenLastCalledWith({ kind: "keep" });
    });
});
