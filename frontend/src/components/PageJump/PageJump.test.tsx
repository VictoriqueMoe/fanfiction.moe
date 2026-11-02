import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { PageJump } from "./PageJump";

describe("PageJump", () => {
    it("turns to the page typed into it and closes", async () => {
        // given
        const onJump = vi.fn();
        const user = userEvent.setup();
        renderWithProviders(<PageJump label="Pages 3 and 4 of 24 in this chapter" pages={24} onJump={onJump} />);

        // when
        await user.click(screen.getByRole("button", { name: "Pages 3 and 4 of 24 in this chapter, go to a page" }));
        await user.type(screen.getByRole("spinbutton", { name: "Go to page, 1 to 24" }), "17");
        await user.click(screen.getByRole("button", { name: "Go" }));

        // then
        expect(onJump).toHaveBeenCalledWith(17);
        expect(screen.queryByRole("spinbutton")).not.toBeInTheDocument();
    });

    it("refuses a page outside the chapter and says which pages exist", async () => {
        // given
        const onJump = vi.fn();
        const user = userEvent.setup();
        renderWithProviders(<PageJump label="Page 1 of 24 in this chapter" pages={24} onJump={onJump} />);

        // when
        await user.click(screen.getByRole("button", { name: "Page 1 of 24 in this chapter, go to a page" }));
        await user.type(screen.getByRole("spinbutton", { name: "Go to page, 1 to 24" }), "30");
        await user.click(screen.getByRole("button", { name: "Go" }));

        // then
        expect(onJump).not.toHaveBeenCalled();
        expect(screen.getByText("Pick a page from 1 to 24.")).toBeInTheDocument();
    });

    it("closes on Escape without turning", async () => {
        // given
        const onJump = vi.fn();
        const user = userEvent.setup();
        renderWithProviders(<PageJump label="Page 1 of 24 in this chapter" pages={24} onJump={onJump} />);
        await user.click(screen.getByRole("button", { name: "Page 1 of 24 in this chapter, go to a page" }));

        // when
        await user.keyboard("{Escape}");

        // then
        expect(onJump).not.toHaveBeenCalled();
        expect(screen.getByRole("button", { name: "Page 1 of 24 in this chapter, go to a page" })).toBeInTheDocument();
    });
});
