import { describe, expect, it } from "vitest";
import type { ChatMessage, ChatRoom } from "../types/api";
import {
    type MessagePages,
    olderCursor,
    otherMember,
    seenByOther,
    threadOf,
    withMessage,
    withoutMessage,
    withRoomRead,
    withUnread,
} from "./chat";

const me = { id: "u-me", username: "marginalia", display_name: "" };
const them = { id: "u-them", username: "lanternlight", display_name: "Lantern Light" };

function message(id: string, createdAt: string, extra: Partial<ChatMessage> = {}): ChatMessage {
    return { id, room_id: "r1", sender: me, body: id, created_at: createdAt, media: [], ...extra };
}

const pages: MessagePages = {
    pages: [
        { messages: [message("m3", "2026-11-03T10:03:00Z"), message("m4", "2026-11-03T10:04:00Z")], limit: 2 },
        { messages: [message("m1", "2026-11-03T10:01:00Z"), message("m2", "2026-11-03T10:02:00Z")], limit: 2 },
    ],
    pageParams: ["", "2026-11-03T10:03:00Z|m3"],
};

describe("threadOf", () => {
    it("reads the pages oldest first", () => {
        // when
        const ids = threadOf(pages).map(m => m.id);

        // then
        expect(ids).toEqual(["m1", "m2", "m3", "m4"]);
    });
});

describe("olderCursor", () => {
    it.each([
        { name: "a full page points before its oldest message", page: pages.pages[0], want: "2026-11-03T10:03:00Z|m3" },
        {
            name: "a short page has nothing older",
            page: { messages: [message("m1", "2026-11-03T10:01:00Z")], limit: 2 },
            want: undefined,
        },
    ])("$name", ({ page, want }) => {
        // when
        const cursor = olderCursor(page);

        // then
        expect(cursor).toBe(want);
    });
});

describe("withMessage", () => {
    it("adds a new message to the end of the newest page", () => {
        // when
        const next = withMessage(pages, message("m5", "2026-11-03T10:05:00Z"));

        // then
        expect(threadOf(next).map(m => m.id)).toEqual(["m1", "m2", "m3", "m4", "m5"]);
    });

    it("replaces the message it already holds by its client nonce", () => {
        // given a message shown before the server answered
        const pending = withMessage(
            pages,
            message("local", "2026-11-03T10:05:00Z", { client_nonce: "n-1", body: "hi" }),
        );

        // when the socket delivers the stored copy
        const next = withMessage(pending, message("m5", "2026-11-03T10:05:01Z", { client_nonce: "n-1", body: "hi" }));

        // then
        expect(threadOf(next).map(m => m.id)).toEqual(["m1", "m2", "m3", "m4", "m5"]);
    });
});

describe("withoutMessage", () => {
    it("drops a deleted message from whichever page holds it", () => {
        // when
        const next = withoutMessage(pages, "m2");

        // then
        expect(threadOf(next).map(m => m.id)).toEqual(["m1", "m3", "m4"]);
    });
});

describe("conversation helpers", () => {
    const room: ChatRoom = {
        id: "r1",
        members: [me, them],
        created_at: "2026-11-03T10:00:00Z",
        unread: false,
        other_read_at: "2026-11-03T10:03:30Z",
    };

    it("finds the other member", () => {
        // when
        const other = otherMember(room, me.id);

        // then
        expect(other?.username).toBe("lanternlight");
    });

    it.each([
        { id: "m3", createdAt: "2026-11-03T10:03:00Z", want: true },
        { id: "m4", createdAt: "2026-11-03T10:04:00Z", want: false },
    ])("knows whether $id was seen", ({ id, createdAt, want }) => {
        // when
        const seen = seenByOther(room, message(id, createdAt));

        // then
        expect(seen).toBe(want);
    });
});

describe("unread rooms", () => {
    const unreadRoom: ChatRoom = { id: "r1", members: [me, them], created_at: "2026-11-03T10:00:00Z", unread: true };
    const otherRoom: ChatRoom = { ...unreadRoom, id: "r2" };

    it("marks one room read or unread, and leaves a room not loaded yet alone", () => {
        // when
        const read = withUnread(unreadRoom, false);
        const missing = withUnread(undefined, true);

        // then
        expect(read?.unread).toBe(false);
        expect(missing).toBeUndefined();
    });

    it("marks only the read room as read in the list", () => {
        // when
        const list = withRoomRead({ rooms: [unreadRoom, otherRoom] }, "r1");

        // then
        expect(list?.rooms.map(room => room.unread)).toEqual([false, true]);
        expect(withRoomRead(undefined, "r1")).toBeUndefined();
    });
});
