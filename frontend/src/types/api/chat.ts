import type { UserResponse } from "./user";
import type { MediaItem } from "./works";

export type DMsFrom = "nobody" | "following" | "everyone";

export type ChatRoom = {
    id: string;
    members: UserResponse[];
    created_at: string;
    last_message_at?: string;
    other_read_at?: string;
    unread: boolean;
};

export type ChatRoomList = {
    rooms: ChatRoom[];
};

export type ChatReplyPreview = {
    id: string;
    sender_id: string;
    sender_name: string;
    body: string;
};

export type ChatMessage = {
    id: string;
    room_id: string;
    sender: UserResponse;
    body: string;
    created_at: string;
    media: MediaItem[];
    reply_to?: ChatReplyPreview;
    edited_at?: string;
    client_nonce?: string;
};

export type ChatMessageList = {
    messages: ChatMessage[];
    limit: number;
};

export type ResolvedDM = {
    room: ChatRoom | null;
    recipient: UserResponse;
};

export type SentDM = {
    room: ChatRoom;
    message: ChatMessage;
};

export type ChatUnread = {
    count: number;
};
