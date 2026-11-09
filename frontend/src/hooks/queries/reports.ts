import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { listReports } from "../../api/endpoints/report";
import { queryKeys } from "../../api/queryKeys";
import type { PageQuery, ReportStatus } from "../../types/api";

export function useReports(status: ReportStatus, query: PageQuery) {
    const q = useQuery({
        queryKey: queryKeys.reports.list(status, query),
        queryFn: () => listReports(status, query),
        placeholderData: keepPreviousData,
    });

    return { reports: q.data ?? null, loading: q.isLoading, error: q.error };
}
