import { useEffect, useRef } from "react";

const FOLLOW_DISTANCE_PX = 480;

export function useFollowLatest<T extends HTMLElement>(threadKey: string, latestId: string | undefined) {
    const anchor = useRef<T>(null);
    const followedThread = useRef<string | null>(null);

    useEffect(() => {
        const element = anchor.current;
        if (element === null || latestId === undefined) {
            return;
        }

        const fromBottom = document.documentElement.scrollHeight - (window.scrollY + window.innerHeight);
        if (followedThread.current === threadKey && fromBottom > FOLLOW_DISTANCE_PX) {
            return;
        }

        followedThread.current = threadKey;
        element.scrollIntoView({ block: "end" });
    }, [threadKey, latestId]);

    return anchor;
}
