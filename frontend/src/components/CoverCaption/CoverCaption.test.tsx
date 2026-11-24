import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { CoverCaption } from "./CoverCaption";

describe("CoverCaption", () => {
    it("shows the title when the writer gave no caption", () => {
        // when
        const { container } = render(
            <p>
                <CoverCaption caption={undefined} title="Lamps in the Fog" />
            </p>,
        );

        // then
        expect(container).toHaveTextContent("Lamps in the Fog");
    });

    it("shows the writer's caption with its web addresses as links", () => {
        // when
        const { container } = render(
            <p>
                <CoverCaption caption="Art by Avril, https://example.com/avril. Thanks!" title="Lamps in the Fog" />
            </p>,
        );

        // then
        expect(container).toHaveTextContent("Art by Avril, https://example.com/avril. Thanks!");
        expect(container).not.toHaveTextContent("Lamps in the Fog");
        expect(screen.getByRole("link", { name: "https://example.com/avril" })).toHaveAttribute(
            "href",
            "https://example.com/avril",
        );
    });

    it("does not link anything that is not a web address", () => {
        // when
        render(
            <p>
                <CoverCaption caption="javascript:alert(1) by @avril" title="Lamps in the Fog" />
            </p>,
        );

        // then
        expect(screen.queryByRole("link")).not.toBeInTheDocument();
    });
});
