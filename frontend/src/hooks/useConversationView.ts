import { useEffect } from "react";
import { onStatus, sendRaw } from "../api/realtime/socket";
import { useMarkChatRoomRead } from "./mutations/chat";

function roomFrame(type: "join_room" | "leave_room", roomId: string): string {
    return JSON.stringify({ type, data: { room_id: roomId } });
}

export function useConversationView(roomId: string, latestMessageId: string | undefined, unread: boolean): void {
    const { mutate: markRead } = useMarkChatRoomRead();

    useEffect(() => {
        if (roomId === "") {
            return;
        }

        sendRaw(roomFrame("join_room", roomId));
        const stopStatus = onStatus(open => {
            if (open) {
                sendRaw(roomFrame("join_room", roomId));
            }
        });

        return () => {
            stopStatus();
            sendRaw(roomFrame("leave_room", roomId));
        };
    }, [roomId]);

    useEffect(() => {
        if (roomId === "" || latestMessageId === undefined || !unread) {
            return;
        }

        markRead(roomId);
    }, [markRead, roomId, latestMessageId, unread]);
}
