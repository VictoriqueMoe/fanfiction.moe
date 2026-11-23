import { screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import { TagInput } from "./TagInput";

const works = vi.hoisted(() => ({ useTagSuggestions: vi.fn() }));

vi.mock("../../hooks/queries/works", () => works);

beforeEach(() => {
    works.useTagSuggestions.mockReturnValue({
        tags: [
            { tag: "Slow burn", story_count: 12, hidden_count: 0 },
            { tag: "Slowly unravelling", story_count: 1, hidden_count: 0 },
        ],
        error: null,
    });
});

describe("TagInput", () => {
    it("shows each tag as a pill that removes it", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        renderWithProviders(<TagInput value={["Slow burn", "Letters"]} onChange={onChange} error={null} />);

        // when
        await user.click(screen.getByRole("button", { name: "Remove tag: Letters" }));

        // then
        expect(within(screen.getByRole("list", { name: "Tags" })).getAllByRole("listitem")).toHaveLength(2);
        expect(onChange).toHaveBeenCalledWith(["Slow burn"]);
    });

    it("adds what was typed on Enter, before the tags other stories use", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        renderWithProviders(<TagInput value={[]} onChange={onChange} error={null} />);

        // when
        await user.type(screen.getByRole("combobox", { name: "Tags" }), "Slow");

        // then
        const options = screen.getAllByRole("option");
        expect(options.map(option => option.textContent)).toEqual([
            "Add “Slow”",
            "Slow burn12 stories",
            "Slowly unravelling1 story",
        ]);

        // when
        await user.keyboard("{Enter}");

        // then
        expect(onChange).toHaveBeenCalledWith(["Slow"]);
    });

    it("adds a tag other stories use, leaving out the ones the story already has", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        renderWithProviders(<TagInput value={["Slowly unravelling"]} onChange={onChange} error={null} />);

        // when
        await user.type(screen.getByRole("combobox", { name: "Tags" }), "slow burn");

        // then
        expect(screen.getAllByRole("option").map(option => option.textContent)).toEqual(["Slow burn12 stories"]);

        // when
        await user.keyboard("{Enter}");

        // then
        expect(onChange).toHaveBeenCalledWith(["Slowly unravelling", "Slow burn"]);
    });

    it("adds every tag in a pasted list at once", async () => {
        // given
        const user = userEvent.setup();
        const onChange = vi.fn();
        renderWithProviders(<TagInput value={[]} onChange={onChange} error={null} />);
        await user.click(screen.getByRole("combobox", { name: "Tags" }));

        // when
        await user.paste("Bondage, Switching, Found family");

        // then
        expect(screen.getAllByRole("option")[0]).toHaveTextContent("Add 3 tags: Bondage, Switching, Found family");

        // when
        await user.keyboard("{Enter}");

        // then
        expect(onChange).toHaveBeenCalledWith(["Bondage", "Switching", "Found family"]);
    });

    it("stops offering to add more once a story has 200 tags", () => {
        // when
        renderWithProviders(
            <TagInput
                value={Array.from({ length: 200 }, (_, index) => `Tag ${index}`)}
                onChange={vi.fn()}
                error={null}
            />,
        );

        // then
        expect(screen.queryByRole("combobox", { name: "Tags" })).not.toBeInTheDocument();
        expect(screen.getByText("200 tags, the most a story can have.")).toBeInTheDocument();
    });
});
