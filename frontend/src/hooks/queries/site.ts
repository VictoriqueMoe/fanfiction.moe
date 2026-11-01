import { useQuery } from "@tanstack/react-query";
import { getSiteInfo } from "../../api/endpoints/site";
import { queryKeys } from "../../api/queryKeys";

export function useSiteInfoQuery() {
    const query = useQuery({
        queryKey: queryKeys.auth.siteInfo(),
        queryFn: () => getSiteInfo(),
    });

    return {
        siteInfo: query.data ?? null,
        loading: query.isLoading,
        error: query.error,
        refresh: query.refetch,
        dataUpdatedAt: query.dataUpdatedAt,
    };
}
