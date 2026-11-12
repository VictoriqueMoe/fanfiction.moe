import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { renderWithProviders } from "../../../test-utils/render";
import type { ChapterSummary, ReadingState } from "../../../types/api";
import { ContentsList } from "./ContentsList";

const CHAPTERS: ChapterSummary[] = [
    { id: "ch-1", chapter_number: 1, title: "Small Hours", word_count: 618, comment_count: 0, waiting_pictures: 2 },
    { id: "ch-2", chapter_number: 2, title: "The Key", word_count: 802, comment_count: 0, waiting_pictures: 0 },
];

const UNREAD: ReadingState = { chapter_number: 0, read_through: 0 };

describe("ContentsList", () => {
    it("tells the writer which chapters still have pictures to upload", () => {
        // when
        renderWithProviders(<ContentsList workId="work-1" chapters={CHAPTERS} reading={UNREAD} editable />);

        // then
        expect(screen.getByText("2 pictures to upload")).toBeInTheDocument();
        expect(screen.getAllByText(/to upload/)).toHaveLength(1);
    });

    it("says nothing about pictures to readers", () => {
        // when
        renderWithProviders(<ContentsList workId="work-1" chapters={CHAPTERS} reading={UNREAD} />);

        // then
        expect(screen.queryByText(/to upload/)).not.toBeInTheDocument();
    });

    it("ticks the last chapter once it is read, even though the reader is still on it", () => {
        // when
        renderWithProviders(
            <ContentsList workId="work-1" chapters={CHAPTERS} reading={{ chapter_number: 2, read_through: 2 }} />,
        );

        // then
        expect(screen.getByRole("link", { name: /The Key, read/ })).toBeInTheDocument();
        expect(screen.queryByText(/where you are/)).not.toBeInTheDocument();
    });

    it("shows where the reader is on a chapter they have not finished", () => {
        // when
        renderWithProviders(
            <ContentsList workId="work-1" chapters={CHAPTERS} reading={{ chapter_number: 2, read_through: 1 }} />,
        );

        // then
        expect(screen.getByRole("link", { name: /Small Hours, read/ })).toBeInTheDocument();
        expect(screen.getByRole("link", { name: /The Key, where you are/ })).toBeInTheDocument();
    });
});
