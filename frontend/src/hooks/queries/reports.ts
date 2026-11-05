import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { listReports } from "../../api/endpoints/report";
import { queryKeys } from "../../api/queryKeys";
import type { ReportStatus } from "../../types/api";

export const REPORTS_PAGE_SIZE = 50;

export function useReports(status: ReportStatus, offset: number) {
    const q = useQuery({
        queryKey: queryKeys.reports.list(status, offset),
        queryFn: () => listReports(status, offset, REPORTS_PAGE_SIZE),
        placeholderData: keepPreviousData,
    });

    return { reports: q.data ?? null, loading: q.isLoading, error: q.error };
}
