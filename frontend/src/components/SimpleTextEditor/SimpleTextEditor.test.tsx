import { act, screen } from "@testing-library/react";
import { createRef } from "react";
import { describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { SimpleTextEditor, type SimpleTextEditorHandle } from "./SimpleTextEditor";

describe("SimpleTextEditor", () => {
    it("shows the text with only the simple formatting buttons", async () => {
        // when
        renderWithProviders(
            <SimpleTextEditor label="Your comment" value="<p>Hello <strong>there</strong></p>" onChange={vi.fn()} />,
        );

        // then
        const box = await screen.findByRole("textbox", { name: "Your comment" });
        expect(box.innerHTML).toContain("Hello <strong>there</strong>");
        for (const name of ["Bold", "Italic", "Strike", "Quote", "Bullets", "Numbers", "Link"]) {
            expect(screen.getByRole("button", { name })).toBeInTheDocument();
        }
        for (const name of ["Heading", "Subheading", "Divider", "No colour"]) {
            expect(screen.queryByRole("button", { name })).not.toBeInTheDocument();
        }
    });

    it("adds a picked word at the end, spaced from what is there", async () => {
        // given
        const onChange = vi.fn();
        const editor = createRef<SimpleTextEditorHandle>();
        renderWithProviders(
            <SimpleTextEditor ref={editor} label="Your comment" value="<p>Hello</p>" onChange={onChange} />,
        );
        await screen.findByRole("textbox", { name: "Your comment" });

        // when
        act(() => {
            editor.current?.appendWord("https://i.giphy.com/abc.gif");
        });

        // then
        expect(onChange).toHaveBeenLastCalledWith("<p>Hello https://i.giphy.com/abc.gif </p>");
    });

    it("swaps the name being typed for the person picked", async () => {
        // given a name typed just before the caret
        const onChange = vi.fn();
        const editor = createRef<SimpleTextEditorHandle>();
        renderWithProviders(
            <SimpleTextEditor ref={editor} label="Your comment" value="<p>hi</p>" onChange={onChange} />,
        );
        await screen.findByRole("textbox", { name: "Your comment" });
        act(() => {
            editor.current?.appendWord("@lan");
        });

        // when
        act(() => {
            editor.current?.replaceBeforeCaret("@lan ".length, "@lanternlight ");
        });

        // then
        expect(onChange).toHaveBeenLastCalledWith("<p>hi @lanternlight </p>");
    });

    it("hands back nothing when the box has no words", async () => {
        // given
        const onChange = vi.fn();
        const editor = createRef<SimpleTextEditorHandle>();
        renderWithProviders(<SimpleTextEditor ref={editor} label="Your comment" value="" onChange={onChange} />);
        await screen.findByRole("textbox", { name: "Your comment" });

        // when
        act(() => {
            editor.current?.replaceBeforeCaret(0, " ");
        });

        // then
        expect(onChange).toHaveBeenLastCalledWith("");
    });

    it("clears when the page empties the value, as after posting", async () => {
        // given
        const { rerender } = renderWithProviders(
            <SimpleTextEditor label="Your comment" value="<p>Posted</p>" onChange={vi.fn()} />,
        );
        const box = await screen.findByRole("textbox", { name: "Your comment" });

        // when
        rerender(<SimpleTextEditor label="Your comment" value="" onChange={vi.fn()} />);

        // then
        expect(box).toHaveTextContent("");
    });
});
