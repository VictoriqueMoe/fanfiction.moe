import { useState } from "react";
import { useSearchParams } from "react-router";
import { LocalStorage, STORAGE_KEYS } from "../platform/localStore";
import type { SortDirection } from "../types/api";
import type { PagedList } from "./usePagedList";

export type TableSortOption<T extends string = string> = {
    value: T;
    label: string;
    direction?: SortDirection;
};

export type TableSort = {
    options: readonly TableSortOption[];
    value: string;
    direction: SortDirection;
    choose: (value: string) => void;
    chooseDirection: (direction: SortDirection) => void;
};

type RememberedSort = {
    sort: string;
    direction: SortDirection;
};

function directionFrom(raw: string | null): SortDirection | undefined {
    return raw === "asc" || raw === "desc" ? raw : undefined;
}

function naturalDirection(option: TableSortOption): SortDirection {
    return option.direction ?? "desc";
}

export function useTableSort<T extends string>(
    list: string,
    table: PagedList,
    options: readonly TableSortOption<T>[],
): TableSort & { value: T } {
    const [params] = useSearchParams();
    const storageKey = STORAGE_KEYS.TABLE_SORT(list);
    const [remembered, setRemembered] = useState(() => LocalStorage.getJSON<RememberedSort>(storageKey));
    const known = (raw: string | null | undefined) => options.find(option => option.value === raw);
    const first = options[0];
    const linked = known(params.get("sort"));
    const chosen = linked ?? known(remembered?.sort) ?? first;
    const saved =
        linked === undefined && remembered?.sort === chosen.value ? directionFrom(remembered.direction) : undefined;
    const direction = directionFrom(params.get("dir")) ?? saved ?? naturalDirection(chosen);

    const apply = (next: TableSortOption<T>, nextDirection: SortDirection) => {
        const choice = { sort: next.value, direction: nextDirection };

        LocalStorage.setJSON(storageKey, choice);
        setRemembered(choice);
        table.setFilters({
            sort: next.value === first.value ? null : next.value,
            dir: nextDirection === naturalDirection(next) ? null : nextDirection,
        });
    };

    return {
        options,
        value: chosen.value,
        direction,
        choose: value => {
            const next = known(value);
            if (next !== undefined) {
                apply(next, naturalDirection(next));
            }
        },
        chooseDirection: nextDirection => {
            apply(chosen, nextDirection);
        },
    };
}
