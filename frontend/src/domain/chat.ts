import type { ChatMessage, ChatMessageList, ChatRoom, ChatRoomList, UserResponse } from "../types/api";

export type MessagePages = {
    pages: ChatMessageList[];
    pageParams: unknown[];
};

export function cursorOf(message: ChatMessage): string {
    return `${message.created_at}|${message.id}`;
}

export function olderCursor(page: ChatMessageList): string | undefined {
    const oldest = page.messages[0];
    if (oldest === undefined || page.messages.length < page.limit) {
        return undefined;
    }

    return cursorOf(oldest);
}

export function threadOf(data: MessagePages | undefined): ChatMessage[] {
    if (data === undefined) {
        return [];
    }

    return [...data.pages].reverse().flatMap(page => page.messages);
}

function samePost(a: ChatMessage, b: ChatMessage): boolean {
    if (a.id === b.id) {
        return true;
    }

    return a.client_nonce !== undefined && a.client_nonce !== "" && a.client_nonce === b.client_nonce;
}

export function withMessage(data: MessagePages | undefined, message: ChatMessage): MessagePages | undefined {
    if (data === undefined || data.pages.length === 0) {
        return data;
    }

    const known = data.pages.some(page => page.messages.some(other => samePost(other, message)));
    if (known) {
        return withEdited(data, message);
    }

    const [newest, ...older] = data.pages;

    return { ...data, pages: [{ ...newest, messages: [...newest.messages, message] }, ...older] };
}

export function withEdited(data: MessagePages | undefined, message: ChatMessage): MessagePages | undefined {
    if (data === undefined) {
        return data;
    }

    return {
        ...data,
        pages: data.pages.map(page => ({
            ...page,
            messages: page.messages.map(other => (samePost(other, message) ? message : other)),
        })),
    };
}

export function withoutMessage(data: MessagePages | undefined, messageId: string): MessagePages | undefined {
    if (data === undefined) {
        return data;
    }

    return {
        ...data,
        pages: data.pages.map(page => ({ ...page, messages: page.messages.filter(other => other.id !== messageId) })),
    };
}

export function withUnread(room: ChatRoom | undefined, unread: boolean): ChatRoom | undefined {
    return room === undefined ? room : { ...room, unread };
}

export function withRoomRead(list: ChatRoomList | undefined, roomId: string): ChatRoomList | undefined {
    if (list === undefined) {
        return list;
    }

    return { ...list, rooms: list.rooms.map(room => (room.id === roomId ? { ...room, unread: false } : room)) };
}

export function otherMember(room: ChatRoom, viewerId: string): UserResponse | null {
    return room.members.find(member => member.id !== viewerId) ?? null;
}

export function seenByOther(room: ChatRoom, message: ChatMessage): boolean {
    if (room.other_read_at === undefined || room.other_read_at === "") {
        return false;
    }

    return Date.parse(room.other_read_at) >= Date.parse(message.created_at);
}
