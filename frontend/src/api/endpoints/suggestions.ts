import type {
    CreatedId,
    PageQuery,
    Suggestion,
    SuggestionFilter,
    SuggestionInput,
    SuggestionList,
    SuggestionStatus,
} from "../../types/api";
import { apiFetch, apiPost, apiPut, buildQueryString } from "../client";

export type SuggestionStatusChange = {
    id: string;
    status: Exclude<SuggestionStatus, "open">;
};

export function listSuggestions(status: SuggestionFilter, query: PageQuery): Promise<SuggestionList> {
    return apiFetch<SuggestionList>(
        `/suggestions${buildQueryString({ status, offset: query.offset, limit: query.limit })}`,
    );
}

export function getSuggestion(id: string): Promise<Suggestion> {
    return apiFetch<Suggestion>(`/suggestions/${id}`);
}

export function createSuggestion(input: SuggestionInput): Promise<CreatedId> {
    return apiPost<CreatedId>("/suggestions", input);
}

export type SuggestionEdit = {
    id: string;
    input: SuggestionInput;
};

export function updateSuggestion({ id, input }: SuggestionEdit): Promise<void> {
    return apiPut<void>(`/suggestions/${id}`, input);
}

export function setSuggestionStatus({ id, status }: SuggestionStatusChange): Promise<void> {
    return apiPut<void>(`/admin/suggestions/${id}/status`, { status });
}
