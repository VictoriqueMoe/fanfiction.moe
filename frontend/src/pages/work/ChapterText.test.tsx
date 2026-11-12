import { screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../test-utils/render";
import type { Chapter } from "../../types/api";
import { ChapterText } from "./ChapterText";

const loaded: { chapter: Chapter | null } = { chapter: null };

vi.mock("../../hooks/queries/works", () => ({
    useChapter: () => ({ chapter: loaded.chapter, loading: false, error: null }),
}));

function chapterWith(notesBefore: string, notesAfter: string): Chapter {
    return {
        id: "chapter-1",
        chapter_number: 1,
        title: "The Stairs",
        word_count: 2,
        comment_count: 0,
        body: "<p>He climbed.</p>",
        notes_before: notesBefore,
        notes_after: notesAfter,
        has_prev: false,
        has_next: false,
        created_at: "2026-11-10T10:00:00Z",
        updated_at: "2026-11-10T10:00:00Z",
    };
}

describe("ChapterText", () => {
    it("puts the notes above and the end notes below the chapter", () => {
        // given
        loaded.chapter = chapterWith("Written for a prompt.", "Thanks for reading.");

        // when
        renderWithProviders(
            <ChapterText workId="work-1" chapter={{ ...loaded.chapter, waiting_pictures: 0 }} titled={false} />,
        );

        // then
        const before = screen.getByRole("complementary", { name: "Chapter notes" });
        const after = screen.getByRole("complementary", { name: "End notes" });
        const body = screen.getByText("He climbed.");
        expect(before).toHaveTextContent("Written for a prompt.");
        expect(after).toHaveTextContent("Thanks for reading.");
        expect(before.compareDocumentPosition(body) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
        expect(body.compareDocumentPosition(after) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
    });

    it("shows no notes boxes for a chapter without notes", () => {
        // given
        loaded.chapter = chapterWith("", "");

        // when
        renderWithProviders(
            <ChapterText workId="work-1" chapter={{ ...loaded.chapter, waiting_pictures: 0 }} titled={false} />,
        );

        // then
        expect(screen.queryByRole("complementary")).not.toBeInTheDocument();
    });
});
