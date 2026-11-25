import { screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { makeWorkSummary } from "../../test-utils/fixtures/works";
import { renderWithProviders } from "../../test-utils/render";
import type { Inspiration, InspirationList, WorkDetail } from "../../types/api";
import { InspiredStories } from "./InspiredStories";
import { RelatedStories } from "./RelatedStories";

const inspired = vi.hoisted(() => ({ list: null as InspirationList | null, error: null as Error | null }));

vi.mock("../../hooks/queries/works", () => ({ useInspiredWorks: () => inspired }));

function story(inspiredBy: Inspiration[]): WorkDetail {
    return {
        ...makeWorkSummary(),
        notes: "",
        allow_download: false,
        allow_kudos: true,
        chapters: [],
        reading_progress: 0,
        read_through: 0,
        viewer_blocked: false,
        viewer_kudos: false,
        viewer_subscribed: false,
        series: [],
        inspired_by: inspiredBy,
        can_edit: false,
        can_add_chapter: false,
    };
}

const author = { id: "user-2", username: "moth", display_name: "Marginalia Moth" };

describe("RelatedStories", () => {
    it("shows nothing for a story inspired by nothing", () => {
        // when
        renderWithProviders(<RelatedStories work={story([])} />);

        // then
        expect(screen.queryByRole("heading", { name: "Related stories" })).not.toBeInTheDocument();
    });

    it("names the stories this one was inspired by", () => {
        // when
        renderWithProviders(
            <RelatedStories work={story([{ id: "story-1", title: "The Key", author, anonymous: false }])} />,
        );

        // then
        expect(screen.getByRole("link", { name: "The Key" }).closest("li")).toHaveTextContent(
            "Inspired by The Key by Marginalia Moth",
        );
    });

    it("names no writer for an anonymous story it was inspired by", () => {
        // when
        renderWithProviders(<RelatedStories work={story([{ id: "story-1", title: "The Key", anonymous: true }])} />);

        // then
        expect(screen.getByRole("link", { name: "The Key" }).closest("li")).toHaveTextContent(
            "Inspired by The Key by Anonymous",
        );
        expect(screen.queryByRole("link", { name: "Marginalia Moth" })).not.toBeInTheDocument();
    });
});

describe("InspiredStories", () => {
    it("shows nothing when no story was inspired by this one", () => {
        // given
        inspired.list = { stories: [], total: 0, hidden_count: 0, limit: 20, offset: 0 };

        // when
        renderWithProviders(<InspiredStories workId="story-1" />);

        // then
        expect(screen.queryByRole("heading", { name: "Stories inspired by this one" })).not.toBeInTheDocument();
    });

    it("pages the stories inspired by this one", () => {
        // given 45 stories inspired by this one, 20 on the page
        inspired.list = {
            stories: [{ id: "story-9", title: "Lantern Song", author, anonymous: false }],
            total: 45,
            hidden_count: 0,
            limit: 20,
            offset: 0,
        };

        // when
        renderWithProviders(<InspiredStories workId="story-1" />);

        // then
        expect(screen.getByRole("heading", { name: "Stories inspired by this one" })).toBeInTheDocument();
        expect(screen.getByRole("link", { name: "Lantern Song" })).toHaveAttribute("href", "/stories/story-9");
        expect(screen.getByText(/of 45/)).toBeInTheDocument();
    });
});
