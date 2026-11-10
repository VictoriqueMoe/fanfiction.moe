import type { UserResponse } from "./user";

export type ReportTargetType =
    | "fanfic"
    | "chapter"
    | "fanfic_comment"
    | "chapter_comment"
    | "universe_comment"
    | "lore_page_comment"
    | "character_comment"
    | "announcement_comment"
    | "suggestion_comment"
    | "bookmark"
    | "universe"
    | "lore_page"
    | "character"
    | "user"
    | "chat_message";

export type ReportStatus = "open" | "resolved" | "all";

export type ReportTarget = {
    type: ReportTargetType;
    id: string;
    contextId?: string;
};

export type CreateReportRequest = {
    target_type: ReportTargetType;
    target_id: string;
    context_id?: string;
    reason: string;
};

export type CreateReportResponse = {
    reported: boolean;
};

export type Report = {
    id: number;
    reporter: UserResponse;
    subject?: UserResponse;
    target_type: ReportTargetType;
    target_id: string;
    context_id?: string;
    excerpt: string;
    reason: string;
    status: "open" | "resolved";
    resolved_by?: string;
    resolved_by_username?: string;
    resolution_comment?: string;
    resolved_at?: string;
    created_at: string;
};

export type ReportList = {
    reports: Report[];
    total: number;
    limit: number;
    offset: number;
};
