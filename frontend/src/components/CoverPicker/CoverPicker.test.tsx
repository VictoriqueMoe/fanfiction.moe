import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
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
        const { container } = renderWithProviders(
            <CoverPicker
                current={null}
                value={{ kind: "keep" }}
                onChange={onChange}
                caption=""
                onCaptionChange={vi.fn()}
                when="when you post the story"
            />,
        );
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
        const { container } = renderWithProviders(
            <CoverPicker
                current={CURRENT}
                value={{ kind: "replace", file: new File(["png"], "lamps.png", { type: "image/png" }) }}
                onChange={vi.fn()}
                caption=""
                onCaptionChange={vi.fn()}
                when="when you post or save the story"
            />,
        );

        // then
        expect(container.querySelector("img")).toHaveAttribute("src", "blob:chosen");
        expect(screen.getByText("lamps.png becomes the cover when you post or save the story.")).toBeInTheDocument();
        expect(screen.getByRole("button", { name: "Keep the old cover" })).toBeInTheDocument();
    });

    it("takes the current cover off, and puts it back", async () => {
        // given a series cover
        const user = userEvent.setup();
        const onChange = vi.fn();
        const { container, rerender } = renderWithProviders(
            <CoverPicker
                current={CURRENT}
                value={{ kind: "keep" }}
                onChange={onChange}
                caption=""
                onCaptionChange={vi.fn()}
                when="when you save the series"
            />,
        );
        expect(container.querySelector("img")).toHaveAttribute("src", CURRENT);

        // when
        await user.click(screen.getByRole("button", { name: "Remove the cover" }));

        // then
        expect(onChange).toHaveBeenLastCalledWith({ kind: "remove" });

        // when
        rerender(
            <CoverPicker
                current={CURRENT}
                value={{ kind: "remove" }}
                onChange={onChange}
                caption=""
                onCaptionChange={vi.fn()}
                when="when you save the series"
            />,
        );
        await user.click(screen.getByRole("button", { name: "Keep the cover" }));

        // then
        expect(container.querySelector("img")).toBeNull();
        expect(screen.getByText("The cover is taken off when you save the series.")).toBeInTheDocument();
        expect(onChange).toHaveBeenLastCalledWith({ kind: "keep" });
    });

    it("refuses a picture over the size limit before it is sent", async () => {
        // given a 2 KB limit
        const user = userEvent.setup();
        const onChange = vi.fn();
        const big = new File([new Uint8Array(4096)], "huge.png", { type: "image/png" });
        const { container } = renderWithProviders(
            <CoverPicker
                current={null}
                value={{ kind: "keep" }}
                onChange={onChange}
                caption=""
                onCaptionChange={vi.fn()}
                when="when you save the series"
            />,
            { siteInfo: { max_image_size: 2048 } },
        );
        const picker = container.querySelector<HTMLInputElement>("input[type=file]");
        if (picker === null) {
            throw new Error("the cover picker is missing");
        }

        // when
        await user.upload(picker, big);

        // then
        expect(screen.getByRole("alert")).toHaveTextContent(
            "huge.png is too large (4.0 KB). Pictures can be up to 2.0 KB.",
        );
        expect(onChange).not.toHaveBeenCalled();
    });

    it("asks for a caption only once there is a cover", async () => {
        // given
        const user = userEvent.setup();
        const onCaptionChange = vi.fn();
        const { rerender } = renderWithProviders(
            <CoverPicker
                current={null}
                value={{ kind: "keep" }}
                onChange={vi.fn()}
                caption=""
                onCaptionChange={onCaptionChange}
                when="when you save the series"
            />,
        );
        expect(screen.queryByRole("textbox", { name: "Caption" })).not.toBeInTheDocument();

        // when
        rerender(
            <CoverPicker
                current={CURRENT}
                value={{ kind: "keep" }}
                onChange={vi.fn()}
                caption=""
                onCaptionChange={onCaptionChange}
                when="when you save the series"
            />,
        );
        await user.type(screen.getByRole("textbox", { name: "Caption" }), "A");

        // then
        expect(onCaptionChange).toHaveBeenLastCalledWith("A");
    });
});
