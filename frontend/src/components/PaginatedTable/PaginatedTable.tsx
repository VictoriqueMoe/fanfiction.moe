import { type ReactNode, useEffect, useRef, useState } from "react";
import { PAGE_SIZES, pageCountOf } from "../../domain/paging";
import { countFormat, hiddenByFilters } from "../../domain/works";
import { SEARCH_DEBOUNCE_MS } from "../../hooks/queries/search";
import type { PagedList } from "../../hooks/usePagedList";
import type { TableSort } from "../../hooks/useTableSort";
import type { TableView, TableViewMode } from "../../hooks/useTableView";
import { SelectField, TextField } from "../FormField/controls";
import { Pagination } from "../Pagination/Pagination";
import { ToggleGroup, type ToggleOption } from "../ToggleGroup/ToggleGroup";
import styles from "./PaginatedTable.module.css";

export type PaginatedTableProps = {
    label: string;
    table: PagedList;
    total: number | null;
    totalCapped?: boolean;
    hidden?: number;
    sort?: TableSort;
    view?: TableView;
    searchLabel?: string;
    empty?: ReactNode;
    children: ReactNode;
};

type TableSearchProps = {
    label: string;
    table: PagedList;
};

const SIZE_OPTIONS = PAGE_SIZES.map(size => ({ value: String(size), label: String(size) }));

const ORDER_OPTIONS = [
    { value: "desc", label: "Descending" },
    { value: "asc", label: "Ascending" },
];

const VIEW_OPTIONS: readonly ToggleOption<TableViewMode>[] = [
    { value: "cards", label: "Cards" },
    { value: "list", label: "List" },
];

function TableSearch({ label, table }: TableSearchProps) {
    const [draft, setDraft] = useState(table.search);
    const input = useRef<HTMLInputElement>(null);
    const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
    const latestTable = useRef(table);

    useEffect(() => {
        latestTable.current = table;
    }, [table]);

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
                        latestTable.current.setSearch(typed.trim());
                    }, SEARCH_DEBOUNCE_MS);
                }}
            />
        </div>
    );
}

function shownRange(table: PagedList, total: number, capped: boolean): string {
    const first = table.query.offset + 1;
    const last = Math.min(table.query.offset + table.pageSize, total);

    return `${countFormat.format(first)} to ${countFormat.format(last)} of ${countFormat.format(total)}${capped ? "+" : ""}`;
}

export function PaginatedTable({
    label,
    table,
    total,
    totalCapped = false,
    hidden = 0,
    sort,
    view,
    searchLabel,
    empty,
    children,
}: PaginatedTableProps) {
    const pageCount = pageCountOf(total ?? 0, table.pageSize);
    const allHidden = total === 0 && hidden > 0;
    const nothingFound = total === 0 && !allHidden && table.search !== "";
    const nothingYet = total === 0 && !allHidden && table.search === "" && empty !== undefined;
    const pager = (
        <Pagination label={`Pages of ${label}`} page={table.page} pageCount={pageCount} hrefFor={table.hrefFor} />
    );

    return (
        <div className={styles.table}>
            <div className={styles.toolbar}>
                {searchLabel !== undefined && <TableSearch label={searchLabel} table={table} />}
                {sort !== undefined && (
                    <div className={styles.sort}>
                        <SelectField
                            label="Sort by"
                            options={sort.options}
                            value={sort.value}
                            onChange={event => {
                                sort.choose(event.target.value);
                            }}
                        />
                    </div>
                )}
                {sort !== undefined && (
                    <div className={styles.order}>
                        <SelectField
                            label="Order"
                            options={ORDER_OPTIONS}
                            value={sort.direction}
                            onChange={event => {
                                sort.chooseDirection(event.target.value === "asc" ? "asc" : "desc");
                            }}
                        />
                    </div>
                )}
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
                {view !== undefined && (
                    <div className={styles.view}>
                        <ToggleGroup label="View as" options={VIEW_OPTIONS} value={view.mode} onChange={view.choose} />
                    </div>
                )}
                <div className={styles.position}>
                    {total !== null && total > 0 && (
                        <p className={styles.count}>
                            {shownRange(table, total, totalCapped)}
                            {hidden > 0 && ` and ${hiddenByFilters(hidden)}`}
                        </p>
                    )}
                    {pager}
                </div>
            </div>
            {allHidden && <p className={styles.empty}>Nothing to show: {hiddenByFilters(hidden)}.</p>}
            {nothingFound && <p className={styles.empty}>Nothing matches “{table.search}”.</p>}
            {nothingYet && <p className={styles.empty}>{empty}</p>}
            {!allHidden && !nothingFound && !nothingYet && children}
            <div className={styles.foot}>{pager}</div>
        </div>
    );
}
