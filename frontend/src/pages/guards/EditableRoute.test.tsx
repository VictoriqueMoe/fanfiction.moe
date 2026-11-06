import { screen } from "@testing-library/react";
import { Route, Routes } from "react-router";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { makeSessionUser } from "../../test-utils/fixtures";
import { renderWithProviders } from "../../test-utils/render";
import { EditableRoute } from "./EditableRoute";

const editable = vi.hoisted(() => ({ useEditable: vi.fn() }));

vi.mock("../../hooks/useEditable", () => editable);

function renderGuarded() {
    return renderWithProviders(
        <Routes>
            <Route element={<EditableRoute resource="story" />}>
                <Route path="/stories/:workId/edit" element={<p>edit page</p>} />
            </Route>
            <Route path="/" element={<p>home page</p>} />
        </Routes>,
        { route: "/stories/s-1/edit", path: "*", user: makeSessionUser() },
    );
}

beforeEach(() => {
    editable.useEditable.mockReset();
});

describe("EditableRoute", () => {
    it("opens the page for someone the server says may edit it", () => {
        // given
        editable.useEditable.mockReturnValue({ loading: false, allowed: true });

        // when
        renderGuarded();

        // then
        expect(screen.getByText("edit page")).toBeInTheDocument();
    });

    it("sends anyone else to the home page", () => {
        // given
        editable.useEditable.mockReturnValue({ loading: false, allowed: false });

        // when
        renderGuarded();

        // then
        expect(screen.getByText("home page")).toBeInTheDocument();
        expect(screen.queryByText("edit page")).not.toBeInTheDocument();
    });

    it("waits while the story loads", () => {
        // given
        editable.useEditable.mockReturnValue({ loading: true, allowed: false });

        // when
        renderGuarded();

        // then
        expect(screen.getByRole("status")).toHaveTextContent("Loading");
    });
});
