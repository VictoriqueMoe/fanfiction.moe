import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeWorkSummary } from "../../test-utils/fixtures/works";
import { renderWithProviders } from "../../test-utils/render";
import { ProfileStories } from "./ProfileTabs";

const member = vi.hoisted(() => ({ isSelf: false }));
const works = vi.hoisted(() => ({ useAuthorWorks: vi.fn(), useLanguages: () => ({ languages: [] }) }));
const move = vi.hoisted(() => ({ mutate: vi.fn(), isPending: false, error: null }));

vi.mock("../../hooks/useMemberProfile", () => ({
    useMemberProfile: () => ({
        profile: { id: "writer-1", username: "marginalia", display_name: "Marginalia" },
        username: "marginalia",
        isSelf: member.isSelf,
        viewerId: member.isSelf ? "writer-1" : null,
    }),
}));
vi.mock("../../hooks/queries/works", () => works);
vi.mock("../../hooks/mutations/works", () => ({ useMoveWorkOnProfile: () => move }));

const STORIES = [
    makeWorkSummary({ id: "work-c", title: "Lanterns" }),
    makeWorkSummary({ id: "work-b", title: "The Key" }),
    makeWorkSummary({ id: "work-a", title: "Small Hours" }),
];

beforeEach(() => {
    member.isSelf = false;
    move.mutate.mockReset();
    works.useAuthorWorks.mockReset();
    works.useAuthorWorks.mockReturnValue({
        list: { fanfics: STORIES, total: 3, limit: 20, offset: 0 },
        loading: false,
        placeholder: false,
        error: null,
    });
});

describe("ProfileStories", () => {
    it("opens a profile in the writer's order", () => {
        // when
        renderWithProviders(<ProfileStories />);

        // then
        expect(works.useAuthorWorks).toHaveBeenCalledWith(
            "marginalia",
            expect.objectContaining({ sort: "profile", direction: "desc" }),
        );
        expect(screen.getByRole("combobox", { name: "Sort by" })).toHaveDisplayValue("Writer's order");
    });

    it("lets the writer move a story earlier, later or to a position", async () => {
        // given
        member.isSelf = true;
        const user = userEvent.setup();
        renderWithProviders(<ProfileStories />);

        // when
        await user.click(screen.getByRole("button", { name: "Move The Key earlier" }));
        await user.click(screen.getByRole("button", { name: "Move The Key later" }));
        const field = screen.getByRole("spinbutton", { name: "Position of Small Hours, out of 3" });
        const shown = field.getAttribute("value");
        await user.clear(field);
        await user.type(field, "1");
        await user.click(screen.getByRole("button", { name: "Move Small Hours to that position" }));

        // then
        expect(shown).toBe("3");
        expect(move.mutate).toHaveBeenNthCalledWith(1, { workId: "work-b", position: 1 }, expect.anything());
        expect(move.mutate).toHaveBeenNthCalledWith(2, { workId: "work-b", position: 3 }, expect.anything());
        expect(move.mutate).toHaveBeenNthCalledWith(3, { workId: "work-a", position: 1 }, expect.anything());
        expect(screen.getByRole("button", { name: "Move Lanterns earlier" })).toBeDisabled();
        expect(screen.getByRole("button", { name: "Move Small Hours later" })).toBeDisabled();
    });

    it("reads a typed position the way the box shows it, so 1e1 is ten and not one", async () => {
        // given
        member.isSelf = true;
        const user = userEvent.setup();
        renderWithProviders(<ProfileStories />);
        const field = screen.getByRole("spinbutton", { name: "Position of Small Hours, out of 3" });

        // when
        await user.clear(field);
        await user.type(field, "1e1");

        // then
        expect(screen.getByRole("button", { name: "Move Small Hours to that position" })).toBeDisabled();
    });

    it("forgets a typed position once the story has moved", async () => {
        // given a number typed for the story at position 3
        member.isSelf = true;
        const user = userEvent.setup();
        const listed = (fanfics: typeof STORIES) => ({
            list: { fanfics, total: 3, limit: 20, offset: 0 },
            loading: false,
            placeholder: false,
            error: null,
        });
        const { rerender } = renderWithProviders(<ProfileStories />);
        await user.clear(screen.getByRole("spinbutton", { name: "Position of Small Hours, out of 3" }));
        await user.type(screen.getByRole("spinbutton", { name: "Position of Small Hours, out of 3" }), "1");

        // when it moves to the top and back again
        works.useAuthorWorks.mockReturnValue(listed([STORIES[2], STORIES[0], STORIES[1]]));
        rerender(<ProfileStories />);
        works.useAuthorWorks.mockReturnValue(listed(STORIES));
        rerender(<ProfileStories />);

        // then
        expect(screen.getByRole("spinbutton", { name: "Position of Small Hours, out of 3" })).toHaveValue(3);
    });

    it("shows no way to move stories to readers", () => {
        // when
        renderWithProviders(<ProfileStories />);

        // then
        expect(screen.getByText("Lanterns")).toBeInTheDocument();
        expect(screen.queryByRole("button", { name: "Move Lanterns later" })).not.toBeInTheDocument();
    });

    it("tells the writer how to arrange while they look at their stories by last updated", () => {
        // given
        member.isSelf = true;

        // when
        renderWithProviders(<ProfileStories />, { route: "/?sort=updated" });

        // then
        expect(works.useAuthorWorks).toHaveBeenCalledWith(
            "marginalia",
            expect.objectContaining({ sort: "updated", direction: "desc" }),
        );
        expect(screen.queryByRole("button", { name: "Move Lanterns later" })).not.toBeInTheDocument();
        expect(screen.getByText(/To arrange your stories, show them in Writer's order/)).toBeInTheDocument();
    });

    it("shows no way to move stories while the previous list is still on screen", () => {
        // given
        member.isSelf = true;
        works.useAuthorWorks.mockReturnValue({
            list: { fanfics: STORIES, total: 3, limit: 20, offset: 0 },
            loading: false,
            placeholder: true,
            error: null,
        });

        // when
        renderWithProviders(<ProfileStories />);

        // then
        expect(screen.getByText("Lanterns")).toBeInTheDocument();
        expect(screen.queryByRole("button", { name: "Move Lanterns later" })).not.toBeInTheDocument();
    });
});
