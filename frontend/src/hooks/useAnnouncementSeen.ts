import { useCallback, useSyncExternalStore } from "react";
import { isUnseen } from "../domain/announcements";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";
import { useLatestAnnouncement } from "./queries/announcements";

const listeners = new Set<() => void>();

function subscribe(listener: () => void): () => void {
    listeners.add(listener);

    return () => {
        listeners.delete(listener);
    };
}

function readSeen(): string | null {
    return LocalStorage.getString(STORAGE_KEYS.ANNOUNCEMENT_SEEN);
}

export function useAnnouncementSeen(): { seenId: string | null; markSeen: (id: string) => void } {
    const seenId = useSyncExternalStore(subscribe, readSeen, readSeen);

    const markSeen = useCallback((id: string) => {
        if (readSeen() === id) {
            return;
        }

        LocalStorage.setString(STORAGE_KEYS.ANNOUNCEMENT_SEEN, id);
        for (const listener of listeners) {
            listener();
        }
    }, []);

    return { seenId, markSeen };
}

export function useUnseenAnnouncement(): boolean {
    const { announcement } = useLatestAnnouncement();
    const { seenId } = useAnnouncementSeen();

    return isUnseen(announcement, seenId);
}
