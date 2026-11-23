import { useQuery } from "@tanstack/react-query";
import { getSession } from "../../api/endpoints/auth";
import { queryKeys } from "../../api/queryKeys";

export function useSession() {
    const query = useQuery({
        queryKey: queryKeys.auth.session(),
        queryFn: () => getSession(),
    });

    return {
        user: query.data ?? null,
        loading: query.isLoading,
        error: query.error,
        refetch: query.refetch,
    };
}
