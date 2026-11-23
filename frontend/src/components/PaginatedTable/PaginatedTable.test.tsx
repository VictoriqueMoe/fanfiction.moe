import { fireEvent, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useLocation } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { usePagedList } from "../../hooks/usePagedList";
import { useTableSort } from "../../hooks/useTableSort";
import { useTableView } from "../../hooks/useTableView";
import { LocalStorage, STORAGE_KEYS } from "../../platform/localStore";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import { PaginatedTable } from "./PaginatedTable";

const saved = vi.hoisted(() => ({ saveSettings: vi.fn() }));

vi.mock("../../hooks/mutations/profile", () => ({ useSaveSettings: () => ({ mutate: saved.saveSettings }) }));

beforeEach(() => {
    saved.saveSettings.mockReset();
});

type HarnessProps = {
    total: number | null;
    hidden?: number;
    empty?: string;
};

function Harness({ total, hidden, empty }: HarnessProps) {
    const table = usePagedList();
    const location = useLocation();

    return (
        <>
            <output data-testid="url">{location.search}</output>
            <output data-testid="query">{JSON.stringify(table.query)}</output>
            <PaginatedTable
                label="Bookmarks"
                table={table}
                total={total}
                hidden={hidden}
                searchLabel="Search bookmarks"
                empty={empty}
            >
                <p>The rows</p>
            </PaginatedTable>
        </>
    );
}

const FANDOMS_SORT = STORAGE_KEYS.TABLE_SORT("fandoms");

const SORTS = [
    { value: "popular", label: "Stories" },
    { value: "name", label: "Name", direction: "asc" as const },
];

function SortedHarness() {
    const table = usePagedList();
    const sort = useTableSort("fandoms", table, SORTS);
    const location = useLocation();

    return (
        <>
            <output data-testid="url">{location.search}</output>
            <output data-testid="sort">{sort.value}</output>
            <PaginatedTable label="Fandoms" table={table} total={300} sort={sort}>
                <p>The rows</p>
            </PaginatedTable>
        </>
    );
}

function ViewedHarness() {
    const table = usePagedList();
    const view = useTableView();
    const location = useLocation();

    return (
        <>
            <output data-testid="url">{location.search}</output>
            <output data-testid="view">{view.mode}</output>
            <PaginatedTable label="Stories" table={table} total={45} view={view}>
                <p>The rows</p>
            </PaginatedTable>
        </>
    );
}

function firstPager() {
    return within(screen.getAllByRole("navigation", { name: "Pages of Bookmarks" })[0]);
}

describe("PaginatedTable sorting", () => {
    it("offers no sort on a list that has only one order", () => {
        // when
        renderWithProviders(<Harness total={45} />, { route: "/shelf", path: "/shelf" });

        // then
        expect(screen.queryByLabelText("Sort by")).not.toBeInTheDocument();
    });

    it("opens on the first sort", () => {
        // when
        renderWithProviders(<SortedHarness />, { route: "/browse", path: "/browse" });

        // then
        expect(screen.getByLabelText("Sort by")).toHaveValue("popular");
        expect(screen.getByTestId("url")).toBeEmptyDOMElement();
    });

    it("goes back to the first page when you pick a sort", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<SortedHarness />, { route: "/browse?page=4", path: "/browse" });

        // when
        await user.selectOptions(screen.getByLabelText("Sort by"), "name");

        // then
        expect(screen.getByTestId("url")).toHaveTextContent("?sort=name");
        expect(screen.getByTestId("sort")).toHaveTextContent("name");
    });

    it("remembers the sort the next time the list opens", async () => {
        // given a sort chosen on an earlier visit
        const user = userEvent.setup();
        const earlier = renderWithProviders(<SortedHarness />, { route: "/browse", path: "/browse" });
        await user.selectOptions(screen.getByLabelText("Sort by"), "name");
        earlier.unmount();

        // when
        renderWithProviders(<SortedHarness />, { route: "/browse", path: "/browse" });

        // then
        expect(screen.getByTestId("sort")).toHaveTextContent("name");
    });

    it("lets a link choose the sort without changing what is remembered", () => {
        // given
        LocalStorage.setJSON(FANDOMS_SORT, { sort: "name", direction: "desc" });

        // when
        renderWithProviders(<SortedHarness />, { route: "/browse?sort=popular", path: "/browse" });

        // then
        expect(screen.getByTestId("sort")).toHaveTextContent("popular");
        expect(screen.getByLabelText("Order")).toHaveValue("desc");
        expect(LocalStorage.getJSON(FANDOMS_SORT)).toEqual({ sort: "name", direction: "desc" });
    });

    it("ignores a remembered sort the list no longer offers", () => {
        // given
        LocalStorage.setJSON(FANDOMS_SORT, { sort: "gone", direction: "asc" });

        // when
        renderWithProviders(<SortedHarness />, { route: "/browse", path: "/browse" });

        // then
        expect(screen.getByTestId("sort")).toHaveTextContent("popular");
        expect(screen.getByLabelText("Order")).toHaveValue("desc");
    });

    it.each([
        { name: "not JSON", write: () => LocalStorage.setString(FANDOMS_SORT, "name") },
        {
            name: "an order it does not know",
            write: () => LocalStorage.setJSON(FANDOMS_SORT, { sort: "name", direction: "up" }),
        },
    ])("ignores a remembered value that is $name", ({ write }) => {
        // given
        write();

        // when
        renderWithProviders(<SortedHarness />, { route: "/browse?page=1", path: "/browse" });

        // then
        expect(screen.getByLabelText("Order")).not.toHaveValue("up");
    });

    it("goes back to the first sort after a remembered one", async () => {
        // given
        const user = userEvent.setup();
        LocalStorage.setJSON(FANDOMS_SORT, { sort: "name", direction: "asc" });
        renderWithProviders(<SortedHarness />, { route: "/browse", path: "/browse" });

        // when
        await user.selectOptions(screen.getByLabelText("Sort by"), "popular");

        // then
        expect(screen.getByTestId("sort")).toHaveTextContent("popular");
        expect(LocalStorage.getJSON(FANDOMS_SORT)).toEqual({ sort: "popular", direction: "desc" });
    });

    it("starts each sort in its own natural order", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<SortedHarness />, { route: "/browse", path: "/browse" });

        // when
        await user.selectOptions(screen.getByLabelText("Sort by"), "name");

        // then
        expect(screen.getByLabelText("Order")).toHaveValue("asc");
        expect(screen.getByTestId("url")).toHaveTextContent("?sort=name");
    });

    it("remembers the order with the sort", async () => {
        // given a sort turned round on an earlier visit
        const user = userEvent.setup();
        const earlier = renderWithProviders(<SortedHarness />, { route: "/browse", path: "/browse" });
        await user.selectOptions(screen.getByLabelText("Sort by"), "name");
        await user.selectOptions(screen.getByLabelText("Order"), "desc");
        earlier.unmount();

        // when
        renderWithProviders(<SortedHarness />, { route: "/browse", path: "/browse" });

        // then
        expect(screen.getByLabelText("Sort by")).toHaveValue("name");
        expect(screen.getByLabelText("Order")).toHaveValue("desc");
    });

    it("puts a turned round sort in the address and starts again from the first page", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<SortedHarness />, { route: "/browse?page=4", path: "/browse" });

        // when
        await user.selectOptions(screen.getByLabelText("Order"), "asc");

        // then
        expect(screen.getByTestId("url")).toHaveTextContent("?dir=asc");
    });

    it("takes the order from a link", () => {
        // when
        renderWithProviders(<SortedHarness />, { route: "/browse?sort=name&dir=desc", path: "/browse" });

        // then
        expect(screen.getByLabelText("Sort by")).toHaveValue("name");
        expect(screen.getByLabelText("Order")).toHaveValue("desc");
    });
});

describe("PaginatedTable view", () => {
    it("offers no choice on a list that only has rows", () => {
        // when
        renderWithProviders(<Harness total={45} />, { route: "/shelf", path: "/shelf" });

        // then
        expect(screen.queryByRole("group", { name: "View as" })).not.toBeInTheDocument();
    });

    it("opens on cards", () => {
        // when
        renderWithProviders(<ViewedHarness />, { route: "/stories", path: "/stories" });

        // then
        expect(screen.getByTestId("view")).toHaveTextContent("cards");
        expect(screen.getByRole("button", { name: "Cards" })).toHaveAttribute("aria-pressed", "true");
    });

    it("switches to the list and stays on the same page", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<ViewedHarness />, { route: "/stories?page=2", path: "/stories" });

        // when
        await user.click(screen.getByRole("button", { name: "List" }));

        // then
        expect(screen.getByTestId("view")).toHaveTextContent("list");
        expect(screen.getByTestId("url")).toHaveTextContent("?page=2");
    });

    it("remembers the choice the next time the list opens", async () => {
        // given a choice made on an earlier visit
        const user = userEvent.setup();
        const earlier = renderWithProviders(<ViewedHarness />, { route: "/stories", path: "/stories" });
        await user.click(screen.getByRole("button", { name: "List" }));
        earlier.unmount();

        // when
        renderWithProviders(<ViewedHarness />, { route: "/stories", path: "/stories" });

        // then
        expect(screen.getByTestId("view")).toHaveTextContent("list");
    });

    it("uses the view chosen on any list for every list", () => {
        // given
        LocalStorage.setString(STORAGE_KEYS.TABLE_VIEW, "list");

        // when
        renderWithProviders(<ViewedHarness />, { route: "/universes", path: "/universes" });

        // then
        expect(screen.getByTestId("view")).toHaveTextContent("list");
    });

    it("uses the view saved to the reader's account over the one on this device", () => {
        // given
        LocalStorage.setString(STORAGE_KEYS.TABLE_VIEW, "cards");
        const reader = makeSessionUser();

        // when
        renderWithProviders(<ViewedHarness />, {
            route: "/stories",
            path: "/stories",
            user: { ...reader, private: { ...reader.private, settings: { list_view: "list" } } },
        });

        // then
        expect(screen.getByTestId("view")).toHaveTextContent("list");
    });

    it("saves a signed-in reader's choice to their account", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<ViewedHarness />, { route: "/stories", path: "/stories", user: makeSessionUser() });

        // when
        await user.click(screen.getByRole("button", { name: "List" }));

        // then
        expect(saved.saveSettings).toHaveBeenCalledWith({ list_view: "list" });
    });

    it("keeps a signed-out visitor's choice on their device only", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<ViewedHarness />, { route: "/stories", path: "/stories" });

        // when
        await user.click(screen.getByRole("button", { name: "List" }));

        // then
        expect(saved.saveSettings).not.toHaveBeenCalled();
        expect(LocalStorage.getString(STORAGE_KEYS.TABLE_VIEW)).toBe("list");
    });

    it("ignores a remembered view it does not know", () => {
        // given
        LocalStorage.setString(STORAGE_KEYS.TABLE_VIEW, "gallery");

        // when
        renderWithProviders(<ViewedHarness />, { route: "/stories", path: "/stories" });

        // then
        expect(screen.getByTestId("view")).toHaveTextContent("cards");
    });
});

describe("PaginatedTable page size", () => {
    it("remembers the page size the next time a list opens", async () => {
        // given a size chosen on an earlier visit
        const user = userEvent.setup();
        const earlier = renderWithProviders(<Harness total={300} />, { route: "/shelf", path: "/shelf" });
        await user.selectOptions(screen.getByLabelText("Per page"), "50");
        earlier.unmount();

        // when
        renderWithProviders(<Harness total={300} />, { route: "/shelf", path: "/shelf" });

        // then
        expect(screen.getByLabelText("Per page")).toHaveValue("50");
        expect(screen.getByTestId("query")).toHaveTextContent('"limit":50');
    });

    it("lets a link choose the size without changing what is remembered", () => {
        // given
        LocalStorage.setString(STORAGE_KEYS.PAGE_SIZE, "50");

        // when
        renderWithProviders(<Harness total={300} />, { route: "/shelf?per=100", path: "/shelf" });

        // then
        expect(screen.getByLabelText("Per page")).toHaveValue("100");
        expect(LocalStorage.getString(STORAGE_KEYS.PAGE_SIZE)).toBe("50");
    });

    it("goes back to the default size after a remembered one", async () => {
        // given
        const user = userEvent.setup();
        LocalStorage.setString(STORAGE_KEYS.PAGE_SIZE, "50");
        renderWithProviders(<Harness total={300} />, { route: "/shelf", path: "/shelf" });

        // when
        await user.selectOptions(screen.getByLabelText("Per page"), "20");

        // then
        expect(screen.getByLabelText("Per page")).toHaveValue("20");
        expect(LocalStorage.getString(STORAGE_KEYS.PAGE_SIZE)).toBe("20");
    });
});

describe("PaginatedTable", () => {
    it("says which rows are showing and offers the pages", () => {
        // when
        renderWithProviders(<Harness total={45} />, { route: "/shelf?page=2", path: "/shelf" });

        // then
        expect(screen.getByText("21 to 40 of 45")).toBeInTheDocument();
        expect(firstPager().getByRole("link", { name: "Page 3" })).toHaveAttribute("href", "/shelf?page=3");
        expect(firstPager().getByRole("link", { name: "Previous" })).toHaveAttribute("href", "/shelf");
        expect(screen.getByTestId("query")).toHaveTextContent('{"offset":20,"limit":20,"search":""}');
    });

    it("goes back to the first page when you pick how many to see", async () => {
        // given
        const user = userEvent.setup();
        renderWithProviders(<Harness total={300} />, { route: "/shelf?page=4", path: "/shelf" });

        // when
        await user.selectOptions(screen.getByLabelText("Per page"), "50");

        // then
        expect(screen.getByTestId("url")).toHaveTextContent("?per=50");
        expect(screen.getByTestId("query")).toHaveTextContent('{"offset":0,"limit":50,"search":""}');
    });

    it("keeps the chosen size when you move between pages", () => {
        // when
        renderWithProviders(<Harness total={300} />, { route: "/shelf?per=50", path: "/shelf" });

        // then
        expect(firstPager().getByRole("link", { name: "Page 2" })).toHaveAttribute("href", "/shelf?per=50&page=2");
    });

    it("searches once you pause typing and starts again from the first page", async () => {
        // given
        renderWithProviders(<Harness total={300} />, { route: "/shelf?page=4", path: "/shelf" });

        // when
        fireEvent.change(screen.getByLabelText("Search bookmarks"), { target: { value: " rain " } });

        // then
        expect(screen.getByTestId("url")).toHaveTextContent("?page=4");
        expect(await screen.findByText('{"offset":0,"limit":20,"search":"rain"}')).toBeInTheDocument();
    });

    it("says nothing matched instead of showing the rows", () => {
        // when
        renderWithProviders(<Harness total={0} empty="Nothing kept yet." />, {
            route: "/shelf?search=rain",
            path: "/shelf",
        });

        // then
        expect(screen.getByText("Nothing matches “rain”.")).toBeInTheDocument();
        expect(screen.queryByText("The rows")).not.toBeInTheDocument();
        expect(screen.queryByText("Nothing kept yet.")).not.toBeInTheDocument();
    });

    it("shows the page's own message when the list is empty", () => {
        // when
        renderWithProviders(<Harness total={0} empty="Nothing kept yet." />, { route: "/shelf", path: "/shelf" });

        // then
        expect(screen.getByText("Nothing kept yet.")).toBeInTheDocument();
        expect(screen.queryByText("The rows")).not.toBeInTheDocument();
    });

    it("leaves an empty list to the page when it has no message of its own", () => {
        // when
        renderWithProviders(<Harness total={0} />, { route: "/shelf", path: "/shelf" });

        // then
        expect(screen.getByText("The rows")).toBeInTheDocument();
    });

    it("says how many more the reader's filters hide", () => {
        // when
        renderWithProviders(<Harness total={45} hidden={3} />, { route: "/shelf", path: "/shelf" });

        // then
        expect(screen.getByText("1 to 20 of 45 and 3 hidden due to filters")).toBeInTheDocument();
    });

    it("says everything is hidden instead of calling the list empty", () => {
        // when
        renderWithProviders(<Harness total={0} hidden={2} empty="Nothing kept yet." />, {
            route: "/shelf",
            path: "/shelf",
        });

        // then
        expect(screen.getByText("Nothing to show: 2 hidden due to filters.")).toBeInTheDocument();
        expect(screen.queryByText("Nothing kept yet.")).not.toBeInTheDocument();
        expect(screen.queryByText("The rows")).not.toBeInTheDocument();
    });
});
