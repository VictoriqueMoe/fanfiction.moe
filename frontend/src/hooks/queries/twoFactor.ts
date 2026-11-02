import { useQuery } from "@tanstack/react-query";
import { getTwoFactorStatus } from "../../api/endpoints/twoFactor";
import { queryKeys } from "../../api/queryKeys";

export function useTwoFactorStatus() {
    const query = useQuery({
        queryKey: queryKeys.auth.twoFactor(),
        queryFn: () => getTwoFactorStatus(),
    });

    return {
        status: query.data ?? null,
        loading: query.isLoading,
        error: query.error,
        refetch: query.refetch,
    };
}
