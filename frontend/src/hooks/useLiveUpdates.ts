import { useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { queryKeys } from "../api/queryKeys";
import { parseLiveMessage } from "../api/realtime/live";
import { closeRealtimeSocket, onFrame, onStatus, openRealtimeSocket } from "../api/realtime/socket";
import { reportClientError } from "../api/telemetry";
import type { UnreadCount } from "../types/api";
import { useAuth } from "./useAuth";

export function useLiveUpdates(): void {
    const { user } = useAuth();
    const qc = useQueryClient();
    const sessionKey = user?.id ?? null;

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

            if (message.type === "unread_count") {
                qc.setQueryData<UnreadCount>(queryKeys.notifications.unread(), message.data);
                return;
            }

            if (message.type === "notification") {
                qc.invalidateQueries({ queryKey: queryKeys.notifications.lists(), refetchType: "active" }).catch(
                    (error: unknown) => {
                        reportClientError(error, { source: "realtime" });
                    },
                );
            }
        });

        const stopStatus = onStatus(open => {
            if (!open) {
                return;
            }

            qc.invalidateQueries({ queryKey: queryKeys.notifications.unread() }).catch((error: unknown) => {
                reportClientError(error, { source: "realtime" });
            });
        });

        openRealtimeSocket(sessionKey);

        return () => {
            stopFrames();
            stopStatus();
            closeRealtimeSocket(sessionKey);
        };
    }, [qc, sessionKey]);
}
