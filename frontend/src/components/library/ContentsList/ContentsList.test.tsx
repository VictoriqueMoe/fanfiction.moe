import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { renderWithProviders } from "../../../test-utils/render";
import type { ChapterSummary } from "../../../types/api";
import { ContentsList } from "./ContentsList";

const CHAPTERS: ChapterSummary[] = [
    { id: "ch-1", chapter_number: 1, title: "Small Hours", word_count: 618, comment_count: 0, waiting_pictures: 2 },
    { id: "ch-2", chapter_number: 2, title: "The Key", word_count: 802, comment_count: 0, waiting_pictures: 0 },
];

describe("ContentsList", () => {
    it("tells the writer which chapters still have pictures to upload", () => {
        // when
        renderWithProviders(<ContentsList workId="work-1" chapters={CHAPTERS} progress={0} editable />);

        // then
        expect(screen.getByText("2 pictures to upload")).toBeInTheDocument();
        expect(screen.getAllByText(/to upload/)).toHaveLength(1);
    });

    it("says nothing about pictures to readers", () => {
        // when
        renderWithProviders(<ContentsList workId="work-1" chapters={CHAPTERS} progress={0} />);

        // then
        expect(screen.queryByText(/to upload/)).not.toBeInTheDocument();
    });
});
