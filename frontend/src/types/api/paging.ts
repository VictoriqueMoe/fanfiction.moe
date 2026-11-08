export type SortDirection = "asc" | "desc";

export type PageQuery = {
    offset: number;
    limit: number;
    search: string;
};
