import { useLocation, useSearchParams } from "react-router";
import { pageFrom } from "../domain/filters";
import { DEFAULT_PAGE_SIZE, pageSizeFrom } from "../domain/paging";
import type { PageQuery } from "../types/api";

export type PagedList = {
    page: number;
    pageSize: number;
    search: string;
    query: PageQuery;
    hrefFor: (page: number) => string;
    setPageSize: (size: number) => void;
    setSearch: (search: string) => void;
    setFilter: (name: string, value: string | null) => void;
    keepSize: (next: URLSearchParams) => URLSearchParams;
};

export function usePagedList(prefix = ""): PagedList {
    const [params, setParams] = useSearchParams();
    const { pathname } = useLocation();
    const pageKey = `${prefix}page`;
    const sizeKey = `${prefix}per`;
    const searchKey = `${prefix}search`;
    const page = pageFrom(params, pageKey);
    const pageSize = pageSizeFrom(params.get(sizeKey));
    const search = params.get(searchKey) ?? "";

    const change = (edit: (next: URLSearchParams) => void, replace: boolean) => {
        const next = new URLSearchParams(params);
        edit(next);
        next.delete(pageKey);
        setParams(next, { replace });
    };

    const assign = (next: URLSearchParams, name: string, value: string | null) => {
        if (value === null || value === "") {
            next.delete(name);
            return;
        }

        next.set(name, value);
    };

    return {
        page,
        pageSize,
        search,
        query: { offset: (page - 1) * pageSize, limit: pageSize, search },
        hrefFor: target => {
            const next = new URLSearchParams(params);
            assign(next, pageKey, target > 1 ? String(target) : null);

            const queryString = next.toString();

            return queryString === "" ? pathname : `${pathname}?${queryString}`;
        },
        setPageSize: size => {
            change(next => {
                assign(next, sizeKey, size === DEFAULT_PAGE_SIZE ? null : String(size));
            }, false);
        },
        setSearch: text => {
            change(next => {
                assign(next, searchKey, text);
            }, true);
        },
        setFilter: (name, value) => {
            change(next => {
                assign(next, name, value);
            }, false);
        },
        keepSize: next => {
            assign(next, sizeKey, params.get(sizeKey));

            return next;
        },
    };
}
