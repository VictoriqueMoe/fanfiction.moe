import type { CreateReportRequest, CreateReportResponse, ReportList, ReportStatus } from "../../types/api";
import { apiFetch, apiPost, buildQueryString } from "../client";

export type ReportResolution = {
    id: number;
    comment: string;
};

export function createReport(body: CreateReportRequest): Promise<CreateReportResponse> {
    return apiPost<CreateReportResponse, CreateReportRequest>("/report", body);
}

export function listReports(status: ReportStatus, offset: number, limit: number): Promise<ReportList> {
    return apiFetch<ReportList>(`/admin/reports${buildQueryString({ status, offset, limit })}`);
}

export function resolveReport({ id, comment }: ReportResolution): Promise<void> {
    return apiPost<void, { comment: string }>(`/admin/reports/${id}/resolve`, { comment });
}
