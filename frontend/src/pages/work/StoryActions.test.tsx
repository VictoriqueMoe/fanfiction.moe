import { screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { makeWorkSummary } from "../../test-utils/fixtures/works";
import { renderWithProviders } from "../../test-utils/render";
import type { WorkDetail } from "../../types/api";
import { StoryActions } from "./StoryActions";

const mutation = vi.hoisted(() => ({ mutate: vi.fn(), isPending: false, error: null }));

vi.mock("../../hooks/mutations/works", () => ({ useMarkRead: () => mutation, useForgetReading: () => mutation }));
vi.mock("../../hooks/useIsMobile", () => ({ useIsMobile: () => false }));
vi.mock("../../components/ReportButton/ReportButton", () => ({ ReportButton: () => null }));
vi.mock("./AuthorTools", () => ({ AuthorTools: () => null }));
vi.mock("./ShelfActions", () => ({ ShelfActions: () => null }));
vi.mock("./StoryRemoval", () => ({ StoryRemoval: () => null }));

function story(status: WorkDetail["status"], allowDownload: boolean): WorkDetail {
    return {
        ...makeWorkSummary({ status }),
        notes: "",
        allow_download: allowDownload,
        allow_kudos: true,
        chapters: [],
        reading_progress: 0,
        read_through: 0,
        viewer_blocked: false,
        viewer_kudos: false,
        viewer_subscribed: false,
        series: [],
        inspired_by: [],
        can_edit: false,
        can_add_chapter: false,
    };
}

describe("StoryActions", () => {
    it("offers the downloads to readers only when the writer lets them and the story is posted", () => {
        // given
        const open = story("complete", true);

        // when
        const { unmount } = renderWithProviders(<StoryActions work={open} viewerId="a-reader" />);
        const offered = screen.queryByRole("link", { name: "Download EPUB" }) !== null;
        unmount();
        renderWithProviders(<StoryActions work={story("complete", false)} viewerId="a-reader" />);
        const closed = screen.queryByRole("link", { name: "Download EPUB" }) !== null;

        // then
        expect(offered).toBe(true);
        expect(closed).toBe(false);
    });

    it("always offers the writer the downloads of their own story, a draft included", () => {
        // given
        const draft = story("draft", false);

        // when
        renderWithProviders(<StoryActions work={draft} viewerId={draft.author?.id ?? null} />);

        // then
        expect(screen.getByRole("link", { name: "Download EPUB" })).toBeInTheDocument();
        expect(screen.getByRole("link", { name: "Download HTML" })).toBeInTheDocument();
    });

    it("does not offer a draft's downloads to anyone but its writer", () => {
        // when
        renderWithProviders(<StoryActions work={story("draft", true)} viewerId="a-reader" />);

        // then
        expect(screen.queryByRole("link", { name: "Download EPUB" })).not.toBeInTheDocument();
    });
});
