import { describe, expect, it } from "vitest";
import { DEFAULT_PAGE_SIZE, pageCountOf, pageSizeFrom, pageSlots } from "./paging";

describe("pageSlots", () => {
    it("always takes the same number of slots, so the buttons around them never move", () => {
        // given
        const pageCount = 40;

        // when
        const lengths = Array.from({ length: pageCount }, (_, index) => pageSlots(index + 1, pageCount).length);

        // then
        expect(new Set(lengths)).toEqual(new Set([7]));
    });

    it("lists every page when they all fit", () => {
        // when
        const slots = pageSlots(2, 3);

        // then
        expect(slots).toEqual([
            { kind: "page", page: 1 },
            { kind: "page", page: 2 },
            { kind: "page", page: 3 },
        ]);
    });

    it("shows the current page and its neighbours in the middle of a long run", () => {
        // when
        const pages = pageSlots(20, 40).map(slot => (slot.kind === "page" ? slot.page : "…"));

        // then
        expect(pages).toEqual([1, "…", 19, 20, 21, "…", 40]);
    });

    it("keeps a run of pages at each end", () => {
        // when
        const start = pageSlots(4, 40).map(slot => (slot.kind === "page" ? slot.page : "…"));
        const end = pageSlots(37, 40).map(slot => (slot.kind === "page" ? slot.page : "…"));

        // then
        expect(start).toEqual([1, 2, 3, 4, 5, "…", 40]);
        expect(end).toEqual([1, "…", 36, 37, 38, 39, 40]);
    });

    it("always offers the page after the current one", () => {
        // given
        const pageCount = 40;

        // when
        const missing = Array.from({ length: pageCount - 1 }, (_, index) => index + 1).filter(
            page => !pageSlots(page, pageCount).some(slot => slot.kind === "page" && slot.page === page + 1),
        );

        // then
        expect(missing).toEqual([]);
    });
});

describe("pageSizeFrom", () => {
    it("reads a size the table offers", () => {
        // when / then
        expect(pageSizeFrom("50")).toBe(50);
    });

    it("falls back to the default for anything else", () => {
        // when / then
        expect(pageSizeFrom("7")).toBe(DEFAULT_PAGE_SIZE);
        expect(pageSizeFrom(null)).toBe(DEFAULT_PAGE_SIZE);
    });
});

describe("pageCountOf", () => {
    it("rounds up to hold the last few", () => {
        // when / then
        expect(pageCountOf(41, 20)).toBe(3);
    });

    it("is one page when there is nothing", () => {
        // when / then
        expect(pageCountOf(0, 20)).toBe(1);
    });

    it("stops at the deepest page the server will return", () => {
        // when / then
        expect(pageCountOf(100000, 100)).toBe(11);
    });
});
