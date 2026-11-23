import type { QuickSearchResponse, SearchResponse } from "../../types/api";
import { apiFetch, buildQueryString } from "../client";

export async function quickSearch(
    query: string,
    types: string,
    perType: number,
    language: string,
): Promise<QuickSearchResponse> {
    return apiFetch<QuickSearchResponse>(`/search/quick${buildQueryString({ q: query, types, perType, language })}`);
}

export async function searchSite(
    query: string,
    types: string,
    parents: string,
    limit: number,
    offset: number,
    language: string,
): Promise<SearchResponse> {
    return apiFetch<SearchResponse>(
        `/search${buildQueryString({ q: query, types, parents: parents === "" ? undefined : parents, limit, offset, language })}`,
    );
}
