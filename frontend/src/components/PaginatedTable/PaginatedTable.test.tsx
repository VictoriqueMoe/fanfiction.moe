import { fireEvent, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useLocation } from "react-router";
import { describe, expect, it } from "vitest";
import { usePagedList } from "../../hooks/usePagedList";
import { renderWithProviders } from "../../test-utils/render";
import { PaginatedTable } from "./PaginatedTable";

type HarnessProps = {
    total: number | null;
    empty?: string;
};

function Harness({ total, empty }: HarnessProps) {
    const table = usePagedList();
    const location = useLocation();

    return (
        <>
            <output data-testid="url">{location.search}</output>
            <output data-testid="query">{JSON.stringify(table.query)}</output>
            <PaginatedTable label="Bookmarks" table={table} total={total} searchLabel="Search bookmarks" empty={empty}>
                <p>The rows</p>
            </PaginatedTable>
        </>
    );
}

function firstPager() {
    return within(screen.getAllByRole("navigation", { name: "Pages of Bookmarks" })[0]);
}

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
});
