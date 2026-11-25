import { type Query, useIsFetching, useIsMutating, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";

const SETTLE_FRAMES = 2;

export function useNetworkBusy(): boolean {
    const fetching = useIsFetching();
    const mutating = useIsMutating();

    return fetching + mutating > 0;
}

function firstLoad(query: Query): boolean {
    return query.state.status === "pending";
}

export function useFirstLoadsSettled(watch: string | null): boolean {
    const client = useQueryClient();
    const [settled, setSettled] = useState<string | null>(null);

    useEffect(() => {
        if (watch === null) {
            return;
        }

        const cache = client.getQueryCache();
        const unwatched = new Set<Query>();
        let frame = 0;
        let quiet = 0;

        const check = () => {
            cancelAnimationFrame(frame);
            frame = requestAnimationFrame(() => {
                if (unwatched.size > 0 || client.isFetching({ predicate: firstLoad }) > 0) {
                    quiet = 0;
                    return;
                }

                quiet += 1;
                if (quiet < SETTLE_FRAMES) {
                    check();
                    return;
                }

                setSettled(watch);
            });
        };

        const unsubscribe = cache.subscribe(event => {
            if (event.type === "added" && firstLoad(event.query)) {
                unwatched.add(event.query);
            }
            if (event.type === "observerAdded" || event.type === "removed") {
                unwatched.delete(event.query);
            }

            quiet = 0;
            check();
        });
        check();

        return () => {
            unsubscribe();
            cancelAnimationFrame(frame);
        };
    }, [watch, client]);

    return watch !== null && settled === watch;
}
