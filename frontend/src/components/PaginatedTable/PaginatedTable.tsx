import { type ReactNode, useEffect, useRef, useState } from "react";
import { PAGE_SIZES, pageCountOf } from "../../domain/paging";
import { countFormat } from "../../domain/works";
import { SEARCH_DEBOUNCE_MS } from "../../hooks/queries/search";
import type { PagedList } from "../../hooks/usePagedList";
import { SelectField, TextField } from "../FormField/controls";
import { Pagination } from "../Pagination/Pagination";
import styles from "./PaginatedTable.module.css";

export type PaginatedTableProps = {
    label: string;
    table: PagedList;
    total: number | null;
    searchLabel?: string;
    empty?: ReactNode;
    children: ReactNode;
};

type TableSearchProps = {
    label: string;
    table: PagedList;
};

const SIZE_OPTIONS = PAGE_SIZES.map(size => ({ value: String(size), label: String(size) }));

function TableSearch({ label, table }: TableSearchProps) {
    const [draft, setDraft] = useState(table.search);
    const input = useRef<HTMLInputElement>(null);
    const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);

    useEffect(() => {
        if (document.activeElement !== input.current) {
            setDraft(table.search);
        }
    }, [table.search]);

    useEffect(
        () => () => {
            clearTimeout(timer.current);
        },
        [],
    );

    return (
        <div role="search" className={styles.search}>
            <TextField
                ref={input}
                label={label}
                type="search"
                value={draft}
                onChange={event => {
                    const typed = event.target.value;

                    setDraft(typed);
                    clearTimeout(timer.current);
                    timer.current = setTimeout(() => {
                        table.setSearch(typed.trim());
                    }, SEARCH_DEBOUNCE_MS);
                }}
            />
        </div>
    );
}

function shownRange(table: PagedList, total: number): string {
    const first = table.query.offset + 1;
    const last = Math.min(table.query.offset + table.pageSize, total);

    return `${countFormat.format(first)} to ${countFormat.format(last)} of ${countFormat.format(total)}`;
}

export function PaginatedTable({ label, table, total, searchLabel, empty, children }: PaginatedTableProps) {
    const pageCount = pageCountOf(total ?? 0, table.pageSize);
    const nothingFound = total === 0 && table.search !== "";
    const nothingYet = total === 0 && table.search === "" && empty !== undefined;
    const pager = (
        <Pagination label={`Pages of ${label}`} page={table.page} pageCount={pageCount} hrefFor={table.hrefFor} />
    );

    return (
        <div className={styles.table}>
            <div className={styles.toolbar}>
                {searchLabel !== undefined && <TableSearch label={searchLabel} table={table} />}
                <div className={styles.size}>
                    <SelectField
                        label="Per page"
                        options={SIZE_OPTIONS}
                        value={String(table.pageSize)}
                        onChange={event => {
                            table.setPageSize(Number(event.target.value));
                        }}
                    />
                </div>
                <div className={styles.position}>
                    {total !== null && total > 0 && <p className={styles.count}>{shownRange(table, total)}</p>}
                    {pager}
                </div>
            </div>
            {nothingFound && <p className={styles.empty}>Nothing matches “{table.search}”.</p>}
            {nothingYet && <p className={styles.empty}>{empty}</p>}
            {!nothingFound && !nothingYet && children}
            <div className={styles.foot}>{pager}</div>
        </div>
    );
}
