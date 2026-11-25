import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Link, Route, Routes } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { HeldOutlet } from "./HeldOutlet";

const activity = vi.hoisted(() => ({ settled: false, useFirstLoadsSettled: vi.fn() }));

vi.mock("../../hooks/queries/activity", () => ({ useFirstLoadsSettled: activity.useFirstLoadsSettled }));

function heldBack(text: string): boolean {
    return screen.getByText(text).closest("[aria-hidden='true']") !== null;
}

function pages() {
    return (
        <Routes>
            <Route element={<HeldOutlet />}>
                <Route path="/shelf" element={<Link to="/stories/grey-wolf">Open the story</Link>} />
                <Route path="/stories/:workId" element={<p>The Grey Wolf</p>} />
            </Route>
        </Routes>
    );
}

beforeEach(() => {
    activity.settled = true;
    activity.useFirstLoadsSettled.mockReset();
    activity.useFirstLoadsSettled.mockImplementation((watch: string | null) => watch !== null && activity.settled);
});

describe("HeldOutlet", () => {
    it("keeps the page on screen until the next page has loaded, then swaps them in one go", async () => {
        // given
        const user = userEvent.setup();
        const { rerender } = renderWithProviders(pages(), { route: "/shelf" });
        activity.settled = false;

        // when
        await user.click(screen.getByRole("link", { name: "Open the story" }));

        // then the shelf stays and the story waits out of sight for its own page
        expect(heldBack("Open the story")).toBe(false);
        expect(heldBack("The Grey Wolf")).toBe(true);
        expect(activity.useFirstLoadsSettled).toHaveBeenLastCalledWith(expect.stringContaining("/stories/grey-wolf"));

        // when
        activity.settled = true;
        rerender(pages());

        // then
        expect(screen.queryByText("Open the story")).not.toBeInTheDocument();
        expect(heldBack("The Grey Wolf")).toBe(false);
    });
});
