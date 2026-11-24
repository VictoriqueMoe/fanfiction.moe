import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { Combobox } from "./Combobox";

type Fandom = { id: string; name: string };

const FANDOMS: readonly Fandom[] = [
    { id: "c-gosick", name: "GOSICK" },
    { id: "c-gosick-red", name: "Gosick Red" },
];

function search(query: string): readonly Fandom[] {
    return FANDOMS.filter(fandom => fandom.name.toLowerCase().includes(query.toLowerCase()));
}

function describeFandom(fandom: Fandom) {
    return { id: fandom.id, label: fandom.name };
}

describe("Combobox", () => {
    it("picks the highlighted option with the arrow keys and Enter", async () => {
        // given
        const onSelect = vi.fn();
        renderWithProviders(<Combobox label="Fandom" search={search} describe={describeFandom} onSelect={onSelect} />);

        // when
        await userEvent.type(screen.getByRole("combobox", { name: "Fandom" }), "gos");
        await userEvent.keyboard("{ArrowDown}{Enter}");

        // then
        expect(onSelect).toHaveBeenCalledWith(FANDOMS[1]);
        expect(screen.getByRole("combobox", { name: "Fandom" })).toHaveValue("");
    });

    it("puts options under their group's heading and keeps the arrow keys running through every group", async () => {
        // given
        const onSelect = vi.fn();
        renderWithProviders(
            <Combobox
                label="Look up"
                search={search}
                describe={fandom => ({
                    ...describeFandom(fandom),
                    group: fandom.id === "c-gosick" ? "Fandoms" : "Characters",
                })}
                onSelect={onSelect}
            />,
        );

        // when
        await userEvent.type(screen.getByRole("combobox", { name: "Look up" }), "gos");

        // then
        expect(within(screen.getByRole("group", { name: "Fandoms" })).getByRole("option")).toHaveTextContent("GOSICK");
        expect(within(screen.getByRole("group", { name: "Characters" })).getByRole("option")).toHaveTextContent(
            "Gosick Red",
        );

        // when
        await userEvent.keyboard("{ArrowDown}{Enter}");

        // then
        expect(onSelect).toHaveBeenCalledWith(FANDOMS[1]);
    });

    it("offers to add what was typed when it is not listed", async () => {
        // given
        const onCreate = vi.fn();
        renderWithProviders(
            <Combobox
                label="Fandom"
                search={search}
                describe={describeFandom}
                onSelect={vi.fn()}
                create={{ label: query => `Add “${query}”`, onCreate }}
            />,
        );

        // when
        await userEvent.type(screen.getByRole("combobox", { name: "Fandom" }), "Mushishi");
        await userEvent.click(screen.getByRole("option", { name: "Add “Mushishi”" }));

        // then
        expect(onCreate).toHaveBeenCalledWith("Mushishi");
    });

    it("lists what the search offers for an empty box as soon as it is focused", async () => {
        // given
        renderWithProviders(
            <Combobox label="Character" search={() => FANDOMS} describe={describeFandom} onSelect={vi.fn()} />,
        );

        // when
        await userEvent.click(screen.getByRole("combobox", { name: "Character" }));

        // then
        expect(screen.getAllByRole("option").map(option => option.textContent)).toEqual(["GOSICK", "Gosick Red"]);
    });

    it("shows no list for an empty box when the search offers nothing", async () => {
        // given
        renderWithProviders(<Combobox label="Fandom" search={() => []} describe={describeFandom} onSelect={vi.fn()} />);

        // when
        await userEvent.click(screen.getByRole("combobox", { name: "Fandom" }));

        // then
        expect(screen.getByRole("combobox", { name: "Fandom" })).toHaveAttribute("aria-expanded", "false");
    });

    it("closes the list on Escape and says so to assistive technology", async () => {
        // given
        renderWithProviders(<Combobox label="Fandom" search={search} describe={describeFandom} onSelect={vi.fn()} />);
        const input = screen.getByRole("combobox", { name: "Fandom" });
        await userEvent.type(input, "gos");

        // when
        await userEvent.keyboard("{Escape}");

        // then
        expect(input).toHaveAttribute("aria-expanded", "false");
    });
});
