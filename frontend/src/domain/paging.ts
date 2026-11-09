export type PageSlot = { kind: "page"; page: number } | { kind: "gap"; key: string };

export const PAGE_SIZES: readonly number[] = [20, 50, 100];

export const DEFAULT_PAGE_SIZE: number = PAGE_SIZES[0];

export const LARGEST_PAGE_SIZE: number = PAGE_SIZES[PAGE_SIZES.length - 1];

export const MAX_OFFSET = 1000;

const SLOT_COUNT = 7;
const EDGE_RUN = SLOT_COUNT - 2;

export function pageSizeFrom(raw: string | null): number {
    const size = Number.parseInt(raw ?? "", 10);

    return PAGE_SIZES.find(candidate => candidate === size) ?? DEFAULT_PAGE_SIZE;
}

export function pageCountOf(total: number, pageSize: number): number {
    const reachable = Math.floor(MAX_OFFSET / pageSize) + 1;

    return Math.max(1, Math.min(Math.ceil(total / pageSize), reachable));
}

function pagesBetween(first: number, last: number): PageSlot[] {
    return Array.from({ length: last - first + 1 }, (_, index) => ({ kind: "page", page: first + index }));
}

export function pageSlots(page: number, pageCount: number): PageSlot[] {
    if (pageCount <= SLOT_COUNT) {
        return pagesBetween(1, pageCount);
    }

    const last: PageSlot = { kind: "page", page: pageCount };
    const first: PageSlot = { kind: "page", page: 1 };

    if (page < EDGE_RUN) {
        return [...pagesBetween(1, EDGE_RUN), { kind: "gap", key: "end" }, last];
    }

    if (page > pageCount - EDGE_RUN + 1) {
        return [first, { kind: "gap", key: "start" }, ...pagesBetween(pageCount - EDGE_RUN + 1, pageCount)];
    }

    return [
        first,
        { kind: "gap", key: "start" },
        ...pagesBetween(page - 1, page + 1),
        { kind: "gap", key: "end" },
        last,
    ];
}
