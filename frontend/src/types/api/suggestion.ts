import type { UserResponse as UserSummary } from "./user";

export type SuggestionStatus = "open" | "done" | "archived";

export type SuggestionFilter = SuggestionStatus | "all";

export type Suggestion = {
    id: string;
    author: UserSummary;
    body: string;
    status: SuggestionStatus;
    comment_count: number;
    resolved_at?: string;
    edited_at?: string;
    created_at: string;
};

export type SuggestionList = {
    suggestions: Suggestion[];
    total: number;
    limit: number;
    offset: number;
};

export type SuggestionInput = {
    body: string;
};
