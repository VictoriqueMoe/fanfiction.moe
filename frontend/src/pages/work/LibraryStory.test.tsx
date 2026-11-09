import { screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { makeWorkSummary } from "../../test-utils/fixtures/works";
import { renderWithProviders } from "../../test-utils/render";
import type { FanficSeries, WorkDetail } from "../../types/api";
import { LibraryStory } from "./LibraryStory";

vi.mock("../../hooks/queries/works", () => ({ useLanguages: () => ({ languages: [] }) }));
vi.mock("./StoryActions", () => ({ StoryActions: () => null }));

function storyIn(series: FanficSeries[]): WorkDetail {
    return {
        ...makeWorkSummary({ status: "draft" }),
        notes: "",
        allow_download: false,
        chapters: [],
        reading_progress: 0,
        viewer_blocked: false,
        viewer_kudos: false,
        viewer_subscribed: false,
        series,
        inspired_by: [],
        inspired: [],
        can_edit: false,
        can_add_chapter: false,
    };
}

describe("LibraryStory", () => {
    it("says which part of a series the story is", () => {
        // when
        renderWithProviders(
            <LibraryStory work={storyIn([{ id: "series-1", title: "Lanterns", position: 2, part_count: 5 }])} />,
        );

        // then
        const entry = within(screen.getByRole("list", { name: "Series this story is in" })).getByRole("listitem");
        expect(entry).toHaveTextContent("This story is part 2 of 5 in the series Lanterns");
        expect(within(entry).getByRole("link", { name: "Lanterns" })).toHaveAttribute("href", "/series/series-1");
    });

    it("says nothing about series when the story is in none", () => {
        // when
        renderWithProviders(<LibraryStory work={storyIn([])} />);

        // then
        expect(screen.queryByRole("list", { name: "Series this story is in" })).not.toBeInTheDocument();
    });
});
