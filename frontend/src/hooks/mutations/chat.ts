import { type QueryClient, useMutation, useQueryClient } from "@tanstack/react-query";
import {
    deleteChatMessage,
    editChatMessage,
    leaveChatRoom,
    markChatRoomRead,
    sendChatMessage,
    sendFirstDM,
} from "../../api/endpoints/chat";
import { queryKeys } from "../../api/queryKeys";
import { type MessagePages, withEdited, withMessage, withoutMessage } from "../../domain/chat";
import type { ChatMessage } from "../../types/api";

function storeMessage(qc: QueryClient, message: ChatMessage): void {
    qc.setQueryData<MessagePages>(queryKeys.chat.messages(message.room_id), data => withMessage(data, message));
}

async function refreshRooms(qc: QueryClient): Promise<void> {
    await qc.invalidateQueries({ queryKey: queryKeys.chat.rooms() });
}

export function useSendChatMessage() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: sendChatMessage,
        onSuccess: async message => {
            storeMessage(qc, message);
            await refreshRooms(qc);
        },
    });
}

export function useSendFirstDM() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: sendFirstDM,
        onSuccess: async sent => {
            qc.setQueryData(queryKeys.chat.room(sent.room.id), sent.room);
            await Promise.all([
                refreshRooms(qc),
                qc.invalidateQueries({ queryKey: queryKeys.chat.messages(sent.room.id) }),
            ]);
        },
    });
}

export function useMarkChatRoomRead() {
    const qc = useQueryClient();

    return useMutation({ mutationFn: markChatRoomRead, onSuccess: () => refreshRooms(qc) });
}

export function useEditChatMessage() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: editChatMessage,
        onSuccess: message => {
            qc.setQueryData<MessagePages>(queryKeys.chat.messages(message.room_id), data => withEdited(data, message));
        },
    });
}

export function useDeleteChatMessage(roomId: string) {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: deleteChatMessage,
        onSuccess: (_, messageId) => {
            qc.setQueryData<MessagePages>(queryKeys.chat.messages(roomId), data => withoutMessage(data, messageId));
        },
    });
}

export function useLeaveChatRoom() {
    const qc = useQueryClient();

    return useMutation({
        mutationFn: leaveChatRoom,
        onSuccess: (_, roomId) => {
            qc.removeQueries({ queryKey: queryKeys.chat.messages(roomId) });
            qc.removeQueries({ queryKey: queryKeys.chat.room(roomId) });

            return refreshRooms(qc);
        },
    });
}
