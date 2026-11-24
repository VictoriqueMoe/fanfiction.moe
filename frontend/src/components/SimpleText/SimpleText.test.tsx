import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { SimpleText } from "./SimpleText";

describe("SimpleText", () => {
    it("shows the formatting a writer used", () => {
        // when
        renderWithProviders(
            <SimpleText html="<p><strong>Bold</strong> and <em>italic</em></p><blockquote><p>A quote</p></blockquote><ul><li>One</li></ul>" />,
        );

        // then
        expect(screen.getByText("Bold").tagName).toBe("STRONG");
        expect(screen.getByText("italic").tagName).toBe("EM");
        expect(screen.getByText("A quote").closest("blockquote")).not.toBeNull();
        expect(screen.getByRole("listitem")).toHaveTextContent("One");
    });

    it("turns mentions, web addresses and GIFs into links and pictures", () => {
        // when
        renderWithProviders(
            <SimpleText html="<p>Thanks @lanternglass, see https://example.com/page and https://media2.giphy.com/media/abc123/giphy.gif</p>" />,
        );

        // then
        expect(screen.getByRole("link", { name: "lanternglass" })).toHaveAttribute("href", "/users/lanternglass");
        expect(screen.getByRole("link", { name: "https://example.com/page" })).toHaveAttribute("target", "_blank");
        expect(screen.getByRole("img", { name: "GIF" })).toHaveAttribute(
            "src",
            "https://media2.giphy.com/media/abc123/giphy.gif",
        );
    });

    it("keeps a written link's own words and opens it safely", () => {
        // when
        renderWithProviders(<SimpleText html='<p><a href="https://example.com">my page</a></p>' />);

        // then
        const link = screen.getByRole("link", { name: "my page" });
        expect(link).toHaveAttribute("href", "https://example.com");
        expect(link).toHaveAttribute("rel", "noopener noreferrer nofollow ugc");
    });

    it("leaves out anything that could run code", () => {
        // when
        const { container } = renderWithProviders(
            <SimpleText
                html={
                    '<p onclick="alert(1)">Hi<img src=x onerror="alert(1)"><script>alert(1)</script></p><a href="javascript:alert(1)">bad</a><iframe src="https://example.com"></iframe>'
                }
            />,
        );

        // then
        expect(container.querySelector("script, img, iframe, [onclick], [onerror]")).toBeNull();
        expect(screen.queryByRole("link", { name: "bad" })).not.toBeInTheDocument();
        expect(screen.getByText("bad")).toBeInTheDocument();
    });
});
