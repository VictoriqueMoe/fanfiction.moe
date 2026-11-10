import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeWorkSummary } from "../../../test-utils/fixtures";
import { renderWithProviders } from "../../../test-utils/render";
import { IndexCard } from "./IndexCard";

const overflow = vi.hoisted(() => ({ useOverflowing: vi.fn() }));

vi.mock("../../../hooks/useOverflowing", () => overflow);

const NOW = new Date("2026-11-10T12:00:00Z");

const LONG_SUMMARY =
    "Rubicon 3 was meant to be a simple job. Get in, figure out if the squad was alive or not, and get out.\n\nOf course, things couldn't go that simply.";

beforeEach(() => {
    overflow.useOverflowing.mockReturnValue([{ current: null }, false]);
});

describe("IndexCard", () => {
    it("offers no full summary when the summary fits on the card", () => {
        // when
        renderWithProviders(<IndexCard work={makeWorkSummary({ summary: "A short one." })} now={NOW} />);

        // then
        expect(screen.queryByRole("button", { name: /Full summary/ })).not.toBeInTheDocument();
    });

    it("pops up the whole summary of a story whose summary is cut off", async () => {
        // given
        const user = userEvent.setup();
        overflow.useOverflowing.mockReturnValue([{ current: null }, true]);
        renderWithProviders(
            <IndexCard
                work={makeWorkSummary({ id: "rubicon", title: "Rain over the Wolf", summary: LONG_SUMMARY })}
                now={NOW}
            />,
        );

        // when
        await user.click(screen.getByRole("button", { name: "Full summary of Rain over the Wolf" }));

        // then
        const dialog = screen.getByRole("dialog", { name: "Rain over the Wolf" });
        expect(within(dialog).getByText(/Of course, things couldn't go that simply\./)).toBeInTheDocument();
        expect(within(dialog).getByRole("link", { name: "Open the story" })).toHaveAttribute(
            "href",
            "/stories/rubicon",
        );

        // when
        await user.click(within(dialog).getByRole("button", { name: "Close" }));

        // then
        expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    });
});
