import type { AppNotification, UnreadCount } from "../../types/api";

export type LiveMessage =
    | { type: "notification"; data: AppNotification }
    | { type: "unread_count"; data: UnreadCount }
    | { type: "pong"; data: unknown };

function isObject(value: unknown): value is Record<string, unknown> {
    return typeof value === "object" && value !== null;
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

    if (parsed.type === "unread_count" && isObject(parsed.data) && typeof parsed.data.count === "number") {
        return { type: "unread_count", data: { count: parsed.data.count } };
    }

    if (parsed.type === "notification" && isObject(parsed.data) && typeof parsed.data.id === "number") {
        return { type: "notification", data: parsed.data as AppNotification };
    }

    if (parsed.type === "pong") {
        return { type: "pong", data: parsed.data };
    }

    return null;
}
