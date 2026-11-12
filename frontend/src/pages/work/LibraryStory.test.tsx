import { screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { makeWorkSummary } from "../../test-utils/fixtures/works";
import { renderWithProviders } from "../../test-utils/render";
import type { FanficSeries, WorkDetail } from "../../types/api";
import { LibraryStory } from "./LibraryStory";

vi.mock("../../hooks/queries/works", () => ({ useLanguages: () => ({ languages: [] }) }));
vi.mock("./StoryActions", () => ({ StoryActions: () => null }));

function storyIn(series: FanficSeries[], allowKudos = true): WorkDetail {
    return {
        ...makeWorkSummary({ status: "draft" }),
        notes: "",
        allow_download: false,
        allow_kudos: allowKudos,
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

    it("shows the kudos count on the book card while the writer allows kudos", () => {
        // when
        renderWithProviders(<LibraryStory work={storyIn([])} />);

        // then
        expect(
            within(screen.getByRole("complementary", { name: "About this story" })).getByText("Kudos"),
        ).toBeInTheDocument();
    });

    it("puts an Edit link beside each chapter for someone who may edit the story", () => {
        // given
        const work: WorkDetail = {
            ...storyIn([]),
            can_edit: true,
            chapters: [
                { id: "ch-1", chapter_number: 1, title: "Small Hours", word_count: 618, comment_count: 0, waiting_pictures: 0 },
                { id: "ch-2", chapter_number: 2, title: "The Key", word_count: 802, comment_count: 0, waiting_pictures: 0 },
            ],
        };

        // when
        renderWithProviders(<LibraryStory work={work} />);

        // then
        const contents = within(screen.getByRole("navigation", { name: "Contents" }));
        expect(contents.getByRole("link", { name: "Edit chapter 1" })).toHaveAttribute(
            "href",
            `/stories/${work.id}/chapters/1/edit`,
        );
        expect(contents.getByRole("link", { name: "Edit chapter 2" })).toHaveAttribute(
            "href",
            `/stories/${work.id}/chapters/2/edit`,
        );
    });

    it("shows no chapter Edit links to readers", () => {
        // given
        const work: WorkDetail = {
            ...storyIn([]),
            chapters: [
                { id: "ch-1", chapter_number: 1, title: "Small Hours", word_count: 618, comment_count: 0, waiting_pictures: 0 },
            ],
        };

        // when
        renderWithProviders(<LibraryStory work={work} />);

        // then
        expect(screen.queryByRole("link", { name: "Edit chapter 1" })).not.toBeInTheDocument();
    });

    it("leaves the kudos count off the book card when the writer has turned kudos off", () => {
        // when
        renderWithProviders(<LibraryStory work={storyIn([], false)} />);

        // then
        expect(
            within(screen.getByRole("complementary", { name: "About this story" })).queryByText("Kudos"),
        ).not.toBeInTheDocument();
    });
});
