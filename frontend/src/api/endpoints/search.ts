import type { QuickSearchResponse, SearchResponse } from "../../types/api";
import { apiFetch, buildQueryString } from "../client";

export async function quickSearch(query: string, types: string, perType: number): Promise<QuickSearchResponse> {
    return apiFetch<QuickSearchResponse>(`/search/quick${buildQueryString({ q: query, types, perType })}`);
}

export async function searchSite(
    query: string,
    types: string,
    parents: string,
    limit: number,
    offset: number,
): Promise<SearchResponse> {
    return apiFetch<SearchResponse>(
        `/search${buildQueryString({ q: query, types, parents: parents === "" ? undefined : parents, limit, offset })}`,
    );
}
