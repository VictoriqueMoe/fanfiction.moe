import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useLocation } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeWorkSummary } from "../../test-utils/fixtures/works";
import { renderWithProviders } from "../../test-utils/render";
import { CategoryWorks } from "./CategoryWorks";

const works = vi.hoisted(() => ({
    useWorkList: vi.fn(),
    useLanguages: vi.fn(),
    useGenres: vi.fn(),
}));

vi.mock("../../hooks/queries/works", () => works);

function Page() {
    const { search } = useLocation();

    return (
        <>
            <CategoryWorks categoryId="c1" characters={[]} />
            <output data-testid="address">{search}</output>
        </>
    );
}

function renderAt(route: string) {
    renderWithProviders(<Page />, { route, path: "/categories/c1" });
}

function apiQuery(): URLSearchParams {
    return new URLSearchParams(String(works.useWorkList.mock.lastCall?.[0]));
}

function address(): URLSearchParams {
    return new URLSearchParams(screen.getByTestId("address").textContent);
}

beforeEach(() => {
    works.useWorkList.mockReset();
    works.useLanguages.mockReturnValue({ languages: [] });
    works.useGenres.mockReturnValue({ genres: [] });
    works.useWorkList.mockReturnValue({
        list: { fanfics: [], total: 0, limit: 20, offset: 0 },
        loading: false,
        error: null,
    });
});

describe("CategoryWorks", () => {
    it("offers a search box for the stories", () => {
        // when
        renderAt("/categories/c1");

        // then
        expect(screen.getByLabelText("Search these stories")).toBeInTheDocument();
    });

    it("shows the stories as cards until you pick the list", async () => {
        // given
        const user = userEvent.setup();
        works.useWorkList.mockReturnValue({
            list: { fanfics: [makeWorkSummary()], total: 1, limit: 20, offset: 0 },
            loading: false,
            error: null,
        });
        renderAt("/categories/c1");
        expect(screen.getByRole("article").closest("[data-view]")).toHaveAttribute("data-view", "cards");

        // when
        await user.click(screen.getByRole("button", { name: "List" }));

        // then
        expect(screen.getByRole("article").closest("[data-view]")).toHaveAttribute("data-view", "list");
    });

    it("searches inside this list, in the order the sort says", () => {
        // when
        renderAt("/categories/c1?search=lantern");

        // then
        expect(apiQuery().get("search")).toBe("lantern");
        expect(apiQuery().get("category")).toBe("c1");
        expect(apiQuery().get("sort")).toBe("updated");
        expect(apiQuery().has("q")).toBe(false);
    });

    it("says nothing matches a search instead of inviting a first story", () => {
        // when
        renderAt("/categories/c1?search=lantern");

        // then
        expect(screen.getByText("Nothing matches “lantern”.")).toBeInTheDocument();
        expect(screen.queryByText(/Be the first to post one/)).not.toBeInTheDocument();
    });

    it("keeps the search when a filter changes", async () => {
        // given
        const user = userEvent.setup();
        renderAt("/categories/c1?search=lantern");

        // when
        await user.selectOptions(screen.getByLabelText("Status"), "complete");

        // then
        expect(address().get("search")).toBe("lantern");
        expect(address().get("status")).toBe("complete");
    });

    it("keeps the search and the sort when the filters are reset", async () => {
        // given
        const user = userEvent.setup();
        renderAt("/categories/c1?search=lantern&sort=hits&dir=asc&status=complete");

        // when
        await user.click(screen.getByRole("button", { name: "Reset filters" }));

        // then
        expect(address().get("search")).toBe("lantern");
        expect(address().get("sort")).toBe("hits");
        expect(address().get("dir")).toBe("asc");
        expect(address().has("status")).toBe(false);
    });
});
