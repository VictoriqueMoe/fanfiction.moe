import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { LocalStorage, STORAGE_KEYS } from "../../../platform/localStore";
import { SlipLayout } from "./SlipLayout";

function renderSlip(list: string) {
    return render(
        <SlipLayout list={list} title="Request slip" toggleLabel="Filters" slip={<p>Rating</p>}>
            <p>Stories</p>
        </SlipLayout>,
    );
}

describe("SlipLayout", () => {
    it("remembers a slip the reader collapsed", async () => {
        // given
        renderSlip("fandom-stories");

        // when
        await userEvent.click(screen.getByRole("button", { name: "Collapse", expanded: true }));

        // then
        expect(screen.queryByRole("button", { name: "Collapse" })).not.toBeInTheDocument();
        expect(LocalStorage.getJSON<boolean>(STORAGE_KEYS.SLIP_COLLAPSED("fandom-stories"))).toBe(true);
    });

    it("opens collapsed when the reader left it that way", () => {
        // given
        LocalStorage.setJSON(STORAGE_KEYS.SLIP_COLLAPSED("fandom-stories"), true);

        // when
        renderSlip("fandom-stories");

        // then
        expect(screen.queryByRole("button", { name: "Collapse" })).not.toBeInTheDocument();
    });

    it("keeps each list's choice to itself", () => {
        // given
        LocalStorage.setJSON(STORAGE_KEYS.SLIP_COLLAPSED("fandom-stories"), true);

        // when
        renderSlip("search");

        // then
        expect(screen.getByRole("button", { name: "Collapse", expanded: true })).toBeInTheDocument();
    });
});
