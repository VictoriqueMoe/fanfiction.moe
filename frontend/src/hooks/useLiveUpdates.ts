import { type QueryClient, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef } from "react";
import { queryKeys } from "../api/queryKeys";
import { type LiveMessage, parseLiveMessage } from "../api/realtime/live";
import { closeRealtimeSocket, onFrame, onStatus, openRealtimeSocket } from "../api/realtime/socket";
import { reportClientError } from "../api/telemetry";
import { type MessagePages, withEdited, withMessage, withoutMessage, withRoomRead, withUnread } from "../domain/chat";
import { askNotificationPermission, showDesktopNotification } from "../platform/desktopNotifications";
import type { ChatRoom, ChatRoomList, ChatUnread, UnreadCount } from "../types/api";
import { useAuth } from "./useAuth";

function refresh(qc: QueryClient, queryKey: readonly unknown[]): void {
    qc.invalidateQueries({ queryKey, refetchType: "active" }).catch((error: unknown) => {
        reportClientError(error, { source: "realtime" });
    });
}

function applyLiveMessage(qc: QueryClient, message: LiveMessage, viewerId: string): void {
    switch (message.type) {
        case "unread_count":
            qc.setQueryData<UnreadCount>(queryKeys.notifications.unread(), message.data);
            return;
        case "notification":
            refresh(qc, queryKeys.notifications.lists());
            if (message.data.type === "characters_ready") {
                refresh(qc, queryKeys.works.categoryPrefix());
                refresh(qc, queryKeys.works.charactersPrefix());
            }
            return;
        case "chat_message":
            qc.setQueryData<MessagePages>(queryKeys.chat.messages(message.data.room_id), data =>
                withMessage(data, message.data),
            );
            qc.setQueryData<ChatRoom>(queryKeys.chat.room(message.data.room_id), room =>
                withUnread(room, message.data.sender.id !== viewerId),
            );
            refresh(qc, queryKeys.chat.rooms());
            return;
        case "chat_message_edited":
            qc.setQueryData<MessagePages>(queryKeys.chat.messages(message.data.room_id), data =>
                withEdited(data, message.data),
            );
            return;
        case "chat_message_deleted":
            qc.setQueryData<MessagePages>(queryKeys.chat.messages(message.data.room_id), data =>
                withoutMessage(data, message.data.message_id),
            );
            return;
        case "chat_read":
            qc.setQueryData<ChatUnread>(queryKeys.chat.unread(), { count: message.data.total });
            qc.setQueryData<ChatRoom>(queryKeys.chat.room(message.data.room_id), room => withUnread(room, false));
            if (qc.isFetching({ queryKey: queryKeys.chat.rooms() }) > 0) {
                refresh(qc, queryKeys.chat.rooms());
                return;
            }

            qc.setQueryData<ChatRoomList>(queryKeys.chat.rooms(), list => withRoomRead(list, message.data.room_id));
            return;
        case "chat_unread_bumped":
            qc.setQueryData<ChatUnread>(queryKeys.chat.unread(), { count: message.data.total });
            return;
        case "chat_read_receipt":
            qc.setQueryData<ChatRoom>(queryKeys.chat.room(message.data.room_id), room =>
                room === undefined ? room : { ...room, other_read_at: message.data.read_at },
            );
            return;
        case "chat_room_deleted":
            qc.removeQueries({ queryKey: queryKeys.chat.room(message.data.room_id) });
            refresh(qc, queryKeys.chat.rooms());
            return;
        case "fandom_characters":
            refresh(qc, queryKeys.works.category(message.data.category_id));
            refresh(qc, queryKeys.works.charactersPrefix());
            return;
        case "character_details":
            refresh(qc, queryKeys.universes.character(message.data.character_id));
            return;
        case "new_announcement":
            refresh(qc, queryKeys.announcements.all);
            return;
        case "pong":
            return;
    }
}

export function useLiveUpdates(): void {
    const { user } = useAuth();
    const qc = useQueryClient();
    const sessionKey = user?.id ?? null;
    const popups = user?.private.notification_popups ?? false;
    const popupsRef = useRef(popups);

    useEffect(() => {
        popupsRef.current = popups;

        if (sessionKey !== null && popups) {
            askNotificationPermission();
        }
    }, [sessionKey, popups]);

    useEffect(() => {
        if (sessionKey === null) {
            return;
        }

        const stopFrames = onFrame(raw => {
            const message = parseLiveMessage(raw);
            if (message === null) {
                reportClientError(new Error("unreadable live update"), { source: "realtime" });
                return;
            }

            applyLiveMessage(qc, message, sessionKey);

            if (message.type === "notification" && popupsRef.current) {
                showDesktopNotification(message.data);
            }
        });

        const stopStatus = onStatus(open => {
            if (!open) {
                return;
            }

            refresh(qc, queryKeys.notifications.unread());
            refresh(qc, queryKeys.chat.unread());
            refresh(qc, queryKeys.chat.rooms());
        });

        openRealtimeSocket(sessionKey);

        return () => {
            stopFrames();
            stopStatus();
            closeRealtimeSocket(sessionKey);
        };
    }, [qc, sessionKey]);
}
