import type { AppNotification, ChatMessage, UnreadCount } from "../../types/api";

export type ChatRoomTotal = {
    room_id: string;
    total: number;
};

export type ChatMessageGone = {
    room_id: string;
    message_id: string;
};

export type ChatReadReceipt = {
    room_id: string;
    user_id: string;
    read_at: string;
};

export type LiveMessage =
    | { type: "notification"; data: AppNotification }
    | { type: "unread_count"; data: UnreadCount }
    | { type: "chat_message"; data: ChatMessage }
    | { type: "chat_message_edited"; data: ChatMessage }
    | { type: "chat_message_deleted"; data: ChatMessageGone }
    | { type: "chat_read"; data: ChatRoomTotal }
    | { type: "chat_unread_bumped"; data: ChatRoomTotal }
    | { type: "chat_read_receipt"; data: ChatReadReceipt }
    | { type: "chat_room_deleted"; data: { room_id: string } }
    | { type: "fandom_characters"; data: { category_id: string } }
    | { type: "character_details"; data: { character_id: string } }
    | { type: "new_announcement"; data: { id: string } }
    | { type: "pong"; data: unknown };

function isObject(value: unknown): value is Record<string, unknown> {
    return typeof value === "object" && value !== null;
}

function isChatMessage(value: unknown): value is ChatMessage {
    return (
        isObject(value) && typeof value.id === "string" && typeof value.room_id === "string" && isObject(value.sender)
    );
}

function isRoomTotal(value: unknown): value is ChatRoomTotal {
    return isObject(value) && typeof value.room_id === "string" && typeof value.total === "number";
}

export function parseLiveMessage(raw: string): LiveMessage | null {
    let parsed: unknown;
    try {
        parsed = JSON.parse(raw);
    } catch {
        return null;
    }

    if (!isObject(parsed) || typeof parsed.type !== "string") {
        return null;
    }

    const data = parsed.data;

    switch (parsed.type) {
        case "unread_count":
            return isObject(data) && typeof data.count === "number"
                ? { type: "unread_count", data: { count: data.count } }
                : null;
        case "notification":
            return isObject(data) && typeof data.id === "number"
                ? { type: "notification", data: data as AppNotification }
                : null;
        case "chat_message":
        case "chat_message_edited":
            return isChatMessage(data) ? { type: parsed.type, data } : null;
        case "chat_message_deleted":
            return isObject(data) && typeof data.room_id === "string" && typeof data.message_id === "string"
                ? { type: "chat_message_deleted", data: { room_id: data.room_id, message_id: data.message_id } }
                : null;
        case "chat_read":
        case "chat_unread_bumped":
            return isRoomTotal(data) ? { type: parsed.type, data: { room_id: data.room_id, total: data.total } } : null;
        case "chat_read_receipt":
            return isObject(data) &&
                typeof data.room_id === "string" &&
                typeof data.user_id === "string" &&
                typeof data.read_at === "string"
                ? {
                      type: "chat_read_receipt",
                      data: { room_id: data.room_id, user_id: data.user_id, read_at: data.read_at },
                  }
                : null;
        case "chat_room_deleted":
            return isObject(data) && typeof data.room_id === "string"
                ? { type: "chat_room_deleted", data: { room_id: data.room_id } }
                : null;
        case "fandom_characters":
            return isObject(data) && typeof data.category_id === "string"
                ? { type: "fandom_characters", data: { category_id: data.category_id } }
                : null;
        case "character_details":
            return isObject(data) && typeof data.character_id === "string"
                ? { type: "character_details", data: { character_id: data.character_id } }
                : null;
        case "new_announcement":
            return isObject(data) && typeof data.id === "string"
                ? { type: "new_announcement", data: { id: data.id } }
                : null;
        case "pong":
            return { type: "pong", data };
        default:
            return null;
    }
}
