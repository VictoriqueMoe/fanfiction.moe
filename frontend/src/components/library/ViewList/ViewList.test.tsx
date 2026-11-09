import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { ViewList } from "./ViewList";

describe("ViewList", () => {
    it("uses the list's own card layout when showing cards", () => {
        // when
        render(
            <ViewList view="cards" cardsClassName="shelf">
                <li>One</li>
            </ViewList>,
        );

        // then
        expect(screen.getByRole("list")).toHaveClass("shelf");
        expect(screen.getByRole("list")).toHaveAttribute("data-view", "cards");
    });

    it("drops the card layout when showing the list", () => {
        // when
        render(
            <ViewList view="list" cardsClassName="shelf">
                <li>One</li>
            </ViewList>,
        );

        // then
        expect(screen.getByRole("list")).not.toHaveClass("shelf");
        expect(screen.getByRole("list")).toHaveAttribute("data-view", "list");
    });
});
