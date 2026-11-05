import type {
    ChatMessage,
    ChatMessageList,
    ChatRoom,
    ChatRoomList,
    ChatUnread,
    ResolvedDM,
    SentDM,
} from "../../types/api";
import { apiDelete, apiFetch, apiPatch, apiPost, apiPostFormData, buildQueryString } from "../client";

export type ChatSend = {
    roomId: string;
    body: string;
    files: readonly File[];
    replyToId: string | null;
    clientNonce: string;
};

export type FirstDM = {
    recipientId: string;
    body: string;
    files: readonly File[];
    clientNonce: string;
};

export type ChatEdit = {
    messageId: string;
    body: string;
};

function messageForm(body: string, files: readonly File[], clientNonce: string): FormData {
    const form = new FormData();
    form.append("body", body);
    form.append("client_nonce", clientNonce);
    for (const file of files) {
        form.append("media", file);
    }

    return form;
}

export function listChatRooms(): Promise<ChatRoomList> {
    return apiFetch<ChatRoomList>("/chat/rooms");
}

export function getChatRoom(roomId: string): Promise<ChatRoom> {
    return apiFetch<ChatRoom>(`/chat/rooms/${roomId}`);
}

export function listChatMessages(roomId: string, before: string, limit: number): Promise<ChatMessageList> {
    return apiFetch<ChatMessageList>(
        `/chat/rooms/${roomId}/messages${buildQueryString({ before: before || undefined, limit })}`,
    );
}

export function sendChatMessage({ roomId, body, files, replyToId, clientNonce }: ChatSend): Promise<ChatMessage> {
    const form = messageForm(body, files, clientNonce);
    if (replyToId !== null) {
        form.append("reply_to_id", replyToId);
    }

    return apiPostFormData<ChatMessage>(`/chat/rooms/${roomId}/messages`, form);
}

export function resolveDM(recipientId: string): Promise<ResolvedDM> {
    return apiFetch<ResolvedDM>(`/chat/dm/${recipientId}/resolve`);
}

export function sendFirstDM({ recipientId, body, files, clientNonce }: FirstDM): Promise<SentDM> {
    return apiPostFormData<SentDM>(`/chat/dm/${recipientId}/messages`, messageForm(body, files, clientNonce));
}

export function markChatRoomRead(roomId: string): Promise<void> {
    return apiPost<void>(`/chat/rooms/${roomId}/read`, {});
}

export function leaveChatRoom(roomId: string): Promise<void> {
    return apiDelete<void>(`/chat/rooms/${roomId}`);
}

export function editChatMessage({ messageId, body }: ChatEdit): Promise<ChatMessage> {
    return apiPatch<ChatMessage>(`/chat/messages/${messageId}`, { body });
}

export function deleteChatMessage(messageId: string): Promise<void> {
    return apiDelete<void>(`/chat/messages/${messageId}`);
}

export function getChatUnread(): Promise<ChatUnread> {
    return apiFetch<ChatUnread>("/chat/unread-count");
}
