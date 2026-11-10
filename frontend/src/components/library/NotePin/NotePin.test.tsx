import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Route, Routes } from "react-router";
import { describe, expect, it, vi } from "vitest";
import { renderWithProviders } from "../../../test-utils/render";
import type { AppNotification, UserResponse } from "../../../types/api";
import { NotePin } from "./NotePin";

const markRead = vi.hoisted(() => ({ mutate: vi.fn() }));

vi.mock("../../../hooks/mutations/notifications", () => ({ useMarkNotificationRead: () => markRead }));

function letterNote(read: boolean): AppNotification {
    return {
        id: 7,
        type: "chat_message",
        reference_id: "room-1",
        reference_type: "chat_message:message-9",
        actor: { id: "u1", username: "kazuya", display_name: "Kazuya" } as UserResponse,
        read,
        created_at: "2026-11-10T10:00:00Z",
        count: 1,
    };
}

describe("NotePin", () => {
    it("opens the conversation for an unread letter even before it is marked read", async () => {
        // given marking it read never finishes, as when the unread list drops the note first
        const user = userEvent.setup();
        renderWithProviders(
            <Routes>
                <Route path="/" element={<NotePin notification={letterNote(false)} now={new Date()} />} />
                <Route path="/messages/:roomId" element={<p>The conversation</p>} />
            </Routes>,
        );

        // when
        await user.click(screen.getByRole("link"));

        // then
        expect(screen.getByText("The conversation")).toBeInTheDocument();
        expect(markRead.mutate).toHaveBeenCalledWith(7);
    });
});
