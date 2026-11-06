import { useIsFetching, useIsMutating } from "@tanstack/react-query";

export function useNetworkBusy(): boolean {
    const fetching = useIsFetching();
    const mutating = useIsMutating();

    return fetching + mutating > 0;
}
