export type SearchEntityType = "fanfic" | "fandom" | "universe" | "character" | "user" | "title";

export type SearchResultAuthor = {
    username: string;
    display_name: string;
};

export type SearchResult = {
    type: SearchEntityType;
    id: string;
    parent_id: string | null;
    parent_title: string | null;
    title: string;
    url: string;
    author: SearchResultAuthor;
    created_at: string;
    exact: boolean;
};

export type SearchResponse = {
    results: SearchResult[];
    total: number;
};

export type QuickSearchResponse = {
    results: SearchResult[];
};
